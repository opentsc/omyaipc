package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	installerstate "github.com/opentsc/omyaipc/internal/installer"
	"github.com/opentsc/omyaipc/internal/workspace"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	mu              sync.RWMutex
	ctx             context.Context
	service         *installerstate.Service
	controller      *installerstate.Controller
	workspace       *workspace.Manager
	installTarget   string
	chooseDirectory func(context.Context, wailsruntime.OpenDialogOptions) (string, error)
}

func NewApp(service *installerstate.Service, controller *installerstate.Controller, manager *workspace.Manager) *App {
	app := &App{service: service, controller: controller, workspace: manager, chooseDirectory: wailsruntime.OpenDirectoryDialog}
	if manager != nil {
		app.installTarget = manager.DefaultWorkspace()
	}
	return app
}

func (app *App) startup(ctx context.Context) {
	app.ctx = ctx
}

func (app *App) Check() (installerstate.Snapshot, error) {
	snapshot, err := app.service.Check(app.ctx)
	if err != nil {
		return installerstate.Snapshot{}, err
	}
	installationState := workspace.StateAbsent
	if app.workspace != nil {
		app.mu.RLock()
		target := app.installTarget
		app.mu.RUnlock()
		if target == app.workspace.DefaultWorkspace() {
			installationState = app.workspace.InstallationState()
		} else {
			installationState = app.workspace.InstallationStateAt(target)
		}
	}
	snapshot.Rows = append(snapshot.Rows, workspaceRow(installationState))
	return snapshot, nil
}

func workspaceRow(state workspace.InstallationState) installerstate.Row {
	row := installerstate.Row{ID: "omyaipc", Label: "OMyAIPC", Detail: "Not installed", State: installerstate.StateMissing}
	switch state {
	case workspace.StateInstalled:
		row.State = installerstate.StateInstalled
		row.Detail = "Installed workspace"
	case workspace.StatePartial:
		row.State = installerstate.StateWarning
		row.Detail = "Partial installation"
	case workspace.StateDrifted:
		row.State = installerstate.StateDifferent
		row.Detail = "Installed, but some files differ from this installer"
	}
	return row
}

func (app *App) PrepareInstall() (installerstate.Preview, error) {
	if app.controller == nil {
		return installerstate.Preview{}, fmt.Errorf("installer controller is unavailable")
	}
	app.mu.RLock()
	defer app.mu.RUnlock()
	return app.controller.PrepareInstall(app.installTarget)
}

func (app *App) InstallTarget() string {
	app.mu.RLock()
	defer app.mu.RUnlock()
	return app.installTarget
}

func (app *App) InstallHome() string {
	if app.workspace == nil {
		return ""
	}
	return app.workspace.HomeDirectory()
}

func (app *App) ChooseInstallDirectory(language string) (string, error) {
	if app.workspace == nil || app.chooseDirectory == nil {
		return "", fmt.Errorf("workspace directory chooser is unavailable")
	}
	current := app.InstallTarget()
	title := "Choose the parent directory for OMyAIPC"
	if language == "zh" {
		title = "选择 OMyAIPC 的父目录"
	}
	selected, err := app.chooseDirectory(app.ctx, wailsruntime.OpenDialogOptions{
		DefaultDirectory:     existingDirectory(filepath.Dir(current)),
		Title:                title,
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", fmt.Errorf("choose installation directory: %w", err)
	}
	if selected == "" {
		return current, nil
	}
	target, err := app.workspace.WorkspaceForParent(selected)
	if err != nil {
		return "", err
	}
	app.mu.Lock()
	defer app.mu.Unlock()
	if target == app.installTarget {
		return target, nil
	}
	if app.controller != nil {
		if err := app.controller.InvalidatePreview(); err != nil {
			return "", err
		}
	}
	app.installTarget = target
	return target, nil
}

func existingDirectory(path string) string {
	for path != "" {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
		parent := filepath.Dir(path)
		if parent == path {
			break
		}
		path = parent
	}
	return ""
}

func (app *App) ConfirmInstall(token string) (installerstate.InstallResult, error) {
	if app.controller == nil {
		return installerstate.InstallResult{}, fmt.Errorf("installer controller is unavailable")
	}
	return app.controller.ConfirmInstall(app.ctx, token)
}

func (app *App) CancelInstall(token string) {
	if app.controller != nil {
		app.controller.CancelInstall(token)
	}
}

func (app *App) OpenOMyAIPC() error {
	if app.workspace == nil {
		return fmt.Errorf("workspace manager is unavailable")
	}
	app.mu.RLock()
	target := app.installTarget
	app.mu.RUnlock()
	if state := app.workspace.InstallationStateAt(target); state != workspace.StateInstalled {
		return fmt.Errorf("OMyAIPC installation is not complete")
	}
	ctx := app.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return launchDesktopEntry(ctx, app.workspace.DesktopEntryPath())
}

func launchDesktopEntry(ctx context.Context, desktop string) error {
	info, err := os.Lstat(desktop)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("OMyAIPC application entry is unavailable")
	}
	gio, err := exec.LookPath("gio")
	if err != nil {
		return fmt.Errorf("open OMyAIPC: gio is unavailable")
	}
	output, err := exec.CommandContext(ctx, gio, "launch", desktop).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail != "" {
			return fmt.Errorf("open OMyAIPC: %s", detail)
		}
		return fmt.Errorf("open OMyAIPC: %w", err)
	}
	return nil
}
func (app *App) emitProgress(progress workspace.Progress) {
	if app.ctx != nil {
		wailsruntime.EventsEmit(app.ctx, "installer:progress", progress)
	}
}
