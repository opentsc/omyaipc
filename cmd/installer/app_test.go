package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	installerstate "github.com/opentsc/omyaipc/internal/installer"
	"github.com/opentsc/omyaipc/internal/workspace"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func TestWorkspaceRowDistinguishesInstallationStates(t *testing.T) {
	tests := []struct {
		name       string
		input      workspace.InstallationState
		wantState  installerstate.RowState
		wantDetail string
	}{
		{name: "absent", input: workspace.StateAbsent, wantState: installerstate.StateMissing, wantDetail: "Not installed"},
		{name: "installed", input: workspace.StateInstalled, wantState: installerstate.StateInstalled, wantDetail: "Installed workspace"},
		{name: "partial", input: workspace.StatePartial, wantState: installerstate.StateWarning, wantDetail: "Partial installation"},
		{name: "different", input: workspace.StateDrifted, wantState: installerstate.StateDifferent, wantDetail: "Installed, but some files differ from this installer"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			row := workspaceRow(test.input)
			if row.ID != "omyaipc" || row.State != test.wantState || row.Detail != test.wantDetail {
				t.Fatalf("workspace row = %#v, want state=%q detail=%q", row, test.wantState, test.wantDetail)
			}
		})
	}
}

func TestChooseInstallDirectoryCreatesOMyAIPCChildTarget(t *testing.T) {
	root := t.TempDir()
	manager, err := workspace.New(workspace.Config{
		Home:         filepath.Join(root, "home"),
		DataHome:     filepath.Join(root, "data"),
		PayloadRoot:  filepath.Join(root, "payload"),
		ManifestPath: filepath.Join(root, "manifest"),
		LockPath:     filepath.Join(root, "install.lock"),
	})
	if err != nil {
		t.Fatal(err)
	}
	selected := filepath.Join(root, "selected")
	if err := os.Mkdir(selected, 0o700); err != nil {
		t.Fatal(err)
	}
	app := NewApp(nil, nil, manager)
	if got, want := app.InstallHome(), filepath.Join(root, "home"); got != want {
		t.Fatalf("install home = %q, want %q", got, want)
	}
	app.chooseDirectory = func(_ context.Context, options wailsruntime.OpenDialogOptions) (string, error) {
		if options.Title != "选择 OMyAIPC 的父目录" || !options.CanCreateDirectories {
			t.Fatalf("directory options = %#v", options)
		}
		return selected, nil
	}
	got, err := app.ChooseInstallDirectory("zh")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(selected, "OMyAIPC")
	if got != want || app.InstallTarget() != want {
		t.Fatalf("selected target = %q, app target = %q, want %q", got, app.InstallTarget(), want)
	}
}
