package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/opentsc/omyaipc/internal/gotoolchain"
	"github.com/opentsc/omyaipc/internal/opencode"
	workspacepkg "github.com/opentsc/omyaipc/internal/workspace"
)

type BootstrapLifecycle struct {
	workspace *WorkspaceLifecycle
	opencode  *opencode.Manager
	goTool    *gotoolchain.Manager
	lookPath  func(string) (string, error)
	progress  func(workspacepkg.Progress)
}

func NewBootstrapLifecycle(workspace *WorkspaceLifecycle, openCode *opencode.Manager, goTool *gotoolchain.Manager, progress func(workspacepkg.Progress)) *BootstrapLifecycle {
	return &BootstrapLifecycle{workspace: workspace, opencode: openCode, goTool: goTool, lookPath: exec.LookPath, progress: progress}
}

func (lifecycle *BootstrapLifecycle) InspectInstall(workspacePath string) (Inspection, error) {
	manager, err := lifecycle.workspace.manager.WithWorkspace(workspacePath)
	if err != nil {
		return Inspection{}, err
	}
	inspection := Inspection{}
	if inspection.OpenCodePath, inspection.OpenCodeAction, err = lifecycle.inspectCommand("opencode", lifecycle.opencode.ActivationPath(), lifecycle.opencode.InspectInstall); err != nil {
		return Inspection{}, err
	}
	if inspection.GoPath, inspection.GoAction, err = lifecycle.inspectCommand("go", lifecycle.goTool.ActivationPath(), lifecycle.goTool.InspectInstall); err != nil {
		return Inspection{}, err
	}
	inspection.Fingerprint, err = manager.InspectInstallWithoutHosts()
	return inspection, err
}

func (lifecycle *BootstrapLifecycle) inspectCommand(name, activation string, inspectInstall func() error) (string, string, error) {
	path, err := lifecycle.lookPath(name)
	if err == nil {
		absolute, absErr := filepath.Abs(path)
		if absErr != nil {
			return "", "", fmt.Errorf("resolve %s command: %w", name, absErr)
		}
		return absolute, OpenCodeReuse, nil
	}
	if !errors.Is(err, exec.ErrNotFound) {
		return "", "", fmt.Errorf("inspect %s command: %w", name, err)
	}
	if _, statErr := os.Lstat(activation); statErr == nil {
		return activation, OpenCodeReuse, nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", "", fmt.Errorf("inspect managed %s activation: %w", name, statErr)
	}
	if err := inspectInstall(); err != nil {
		return "", "", err
	}
	return "", OpenCodeInstall, nil
}

func (lifecycle *BootstrapLifecycle) Install(ctx context.Context, inspection Inspection, workspacePath string) (InstallResult, error) {
	if inspection.Fingerprint == "" {
		return InstallResult{}, fmt.Errorf("safety blocked: installation inspection is incomplete")
	}
	manager, err := lifecycle.workspace.manager.WithWorkspace(workspacePath)
	if err != nil {
		return InstallResult{}, err
	}

	openCodePath, openCodePresent, err := lifecycle.detectCommand("opencode", lifecycle.opencode.ActivationPath())
	if err != nil {
		return InstallResult{}, err
	}
	goPath, goPresent, err := lifecycle.detectCommand("go", lifecycle.goTool.ActivationPath())
	if err != nil {
		return InstallResult{}, err
	}
	missing := 0
	if inspection.GoAction == GoInstall {
		missing++
	}
	if inspection.OpenCodeAction == OpenCodeInstall {
		missing++
	}
	workspaceStart := int64(0)
	installedGo := false
	goResult := gotoolchain.Result{}
	if inspection.GoAction == GoInstall {
		if goPresent {
			return InstallResult{}, fmt.Errorf("safety blocked: Go availability changed after preview")
		}
		end := int64(55)
		if missing == 2 {
			end = 30
		}
		goResult, err = lifecycle.goTool.WithProgress(lifecycle.forwardGoProgress(0, end)).Install(ctx)
		if err != nil {
			return InstallResult{}, err
		}
		goPath = lifecycle.goTool.ActivationPath()
		installedGo = true
		workspaceStart = end
	} else if inspection.GoAction == GoReuse {
		if !goPresent || filepath.Clean(goPath) != filepath.Clean(inspection.GoPath) {
			return InstallResult{}, fmt.Errorf("safety blocked: Go availability changed after preview")
		}
	} else {
		return InstallResult{}, fmt.Errorf("safety blocked: Go action is invalid")
	}

	openCodePath, openCodePresent, err = lifecycle.detectCommand("opencode", lifecycle.opencode.ActivationPath())
	if err != nil {
		return InstallResult{}, err
	}
	installedOpenCode := false
	openCodeResult := opencode.OperationResult{}
	if inspection.OpenCodeAction == OpenCodeInstall {
		if openCodePresent {
			return InstallResult{}, fmt.Errorf("safety blocked: OpenCode availability changed after preview")
		}
		start := workspaceStart
		end := int64(55)
		if missing == 2 {
			start = 30
			end = 60
		}
		openCodeResult, err = lifecycle.opencode.WithProgress(lifecycle.forwardOpenCodeProgress(start, end)).Install(ctx, "")
		if err != nil {
			return InstallResult{}, err
		}
		openCodePath = lifecycle.opencode.ActivationPath()
		installedOpenCode = true
		workspaceStart = end
	} else if inspection.OpenCodeAction == OpenCodeReuse {
		if !openCodePresent || filepath.Clean(openCodePath) != filepath.Clean(inspection.OpenCodePath) {
			return InstallResult{}, fmt.Errorf("safety blocked: OpenCode availability changed after preview")
		}
	} else {
		return InstallResult{}, fmt.Errorf("safety blocked: OpenCode action is invalid")
	}

	workspaceProgress := lifecycle.progress
	if workspaceStart > 0 {
		workspaceProgress = lifecycle.forwardWorkspaceProgress(workspaceStart)
	}
	result, err := manager.WithProgress(workspaceProgress).InstallWithHosts(ctx, inspection.Fingerprint, openCodePath, goPath)
	if err != nil {
		return InstallResult{}, err
	}
	evidence := fmt.Sprintf("installed OMyAIPC workspace at %s", result.Workspace)
	if installedOpenCode {
		evidence = fmt.Sprintf("installed OpenCode %s %s; %s", openCodeResult.Version, openCodeResult.Digest, evidence)
	}
	if installedGo {
		evidence = fmt.Sprintf("installed Go %s %s; %s", goResult.Version, goResult.Digest, evidence)
	}
	return InstallResult{
		Workspace:         result.Workspace,
		Evidence:          evidence,
		InstalledOpenCode: installedOpenCode,
		OpenCodeVersion:   openCodeResult.Version,
		InstalledGo:       installedGo,
		GoVersion:         goResult.Version,
	}, nil
}

func (lifecycle *BootstrapLifecycle) detectCommand(name, activation string) (string, bool, error) {
	path, err := lifecycle.lookPath(name)
	if err == nil {
		absolute, absErr := filepath.Abs(path)
		if absErr != nil {
			return "", false, fmt.Errorf("resolve %s command: %w", name, absErr)
		}
		return absolute, true, nil
	}
	if !errors.Is(err, exec.ErrNotFound) {
		return "", false, fmt.Errorf("inspect %s command: %w", name, err)
	}
	if _, statErr := os.Lstat(activation); statErr == nil {
		return activation, true, nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", false, fmt.Errorf("inspect managed %s activation: %w", name, statErr)
	}
	return "", false, nil
}

func (lifecycle *BootstrapLifecycle) forwardGoProgress(start, end int64) func(gotoolchain.Progress) {
	return func(progress gotoolchain.Progress) {
		lifecycle.forwardToolProgress("Go toolchain", start, end, progress.Stage, progress.Status, progress.Current, progress.Total)
	}
}

func (lifecycle *BootstrapLifecycle) forwardOpenCodeProgress(start, end int64) func(opencode.Progress) {
	return func(progress opencode.Progress) {
		lifecycle.forwardToolProgress("OpenCode CLI", start, end, progress.Stage, progress.Status, progress.Current, progress.Total)
	}
}

func (lifecycle *BootstrapLifecycle) forwardToolProgress(label string, start, end int64, stage, status string, current, total int64) {
	if lifecycle.progress == nil {
		return
	}
	span := end - start
	percent := int64(0)
	item := "Preparing " + label
	switch stage {
	case "check":
		item = "Checking " + label + " installation targets"
		if status == "complete" {
			percent = 4
		}
	case "fetch":
		item = "Downloading the latest " + label
		percent = 8
		if total > 0 {
			percent = 8 + current*68/total
		}
	case "verify":
		item = "Verifying the downloaded " + label
		percent = 82
		if status == "complete" {
			percent = 90
		}
	case "activate":
		item = "Activating the verified " + label
		percent = 94
		if status == "complete" {
			percent = 100
		}
	}
	lifecycle.progress(workspacepkg.Progress{Stage: "copy", Status: "running", Current: start + span*percent/100, Total: 100, Item: item})
}

func (lifecycle *BootstrapLifecycle) forwardWorkspaceProgress(start int64) func(workspacepkg.Progress) {
	return func(progress workspacepkg.Progress) {
		if lifecycle.progress == nil {
			return
		}
		if progress.Stage == "check" {
			progress.Stage = "copy"
			progress.Status = "running"
			progress.Current = start
			progress.Total = 100
			progress.Item = "Checking workspace targets after tool activation"
		} else if progress.Stage == "copy" && progress.Total > 0 {
			progress.Current = start + (70-start)*progress.Current/progress.Total
			progress.Total = 100
		}
		lifecycle.progress(progress)
	}
}
