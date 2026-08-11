package installer

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opentsc/omyaipc/internal/gotoolchain"
	"github.com/opentsc/omyaipc/internal/opencode"
	"github.com/opentsc/omyaipc/internal/workspace"
)

func TestPackagedBootstrapInstallsMissingTools(t *testing.T) {
	if os.Getenv("OMYAIPC_LIVE_BOOTSTRAP") != "1" {
		t.Skip("set OMYAIPC_LIVE_BOOTSTRAP=1 for the official-network bootstrap test")
	}
	packageRoot := os.Getenv("OMYAIPC_TEST_INSTALLER_PACKAGE")
	if packageRoot == "" {
		t.Fatal("OMYAIPC_TEST_INSTALLER_PACKAGE is required")
	}
	root := t.TempDir()
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	runtimeRoot := filepath.Join(root, "runtime")
	selected := filepath.Join(root, "selected")
	procRoot := filepath.Join(root, "proc")
	for _, directory := range []string{home, data, runtimeRoot, selected, procRoot} {
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	workspaceManager, err := workspace.New(workspace.Config{
		Home:         home,
		DataHome:     data,
		PayloadRoot:  filepath.Join(packageRoot, "resources", "payload"),
		ManifestPath: filepath.Join(packageRoot, "resources", "payload-manifest.sha256"),
		LockPath:     filepath.Join(runtimeRoot, "workspace.lock"),
	})
	if err != nil {
		t.Fatal(err)
	}
	openCodeManager, err := opencode.New(opencode.Config{
		Home:        home,
		DataHome:    data,
		ProcRoot:    procRoot,
		DesktopPath: filepath.Join(root, "desktop-not-installed"),
		LockPath:    filepath.Join(runtimeRoot, "opencode.lock"),
	})
	if err != nil {
		t.Fatal(err)
	}
	goManager, err := gotoolchain.New(gotoolchain.Config{
		Home:     home,
		DataHome: data,
		LockPath: filepath.Join(runtimeRoot, "go.lock"),
	})
	if err != nil {
		t.Fatal(err)
	}
	lifecycle := NewBootstrapLifecycle(NewWorkspaceLifecycle(workspaceManager), openCodeManager, goManager, nil)
	lifecycle.lookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	target, err := workspaceManager.WorkspaceForParent(selected)
	if err != nil {
		t.Fatal(err)
	}
	inspection, err := lifecycle.InspectInstall(target)
	if err != nil {
		t.Fatalf("inspect fresh bootstrap: %v", err)
	}
	if inspection.OpenCodeAction != OpenCodeInstall || inspection.GoAction != GoInstall {
		t.Fatalf("fresh actions = %#v", inspection)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	result, err := lifecycle.Install(ctx, inspection, target)
	if err != nil {
		t.Fatalf("install fresh bootstrap: %v", err)
	}
	if !result.InstalledOpenCode || !result.InstalledGo || result.OpenCodeVersion == "" || !strings.HasPrefix(result.GoVersion, "go") {
		t.Fatalf("bootstrap result = %#v", result)
	}
	for _, path := range []string{
		target,
		filepath.Join(home, ".local", "bin", "omyaipc"),
		filepath.Join(home, ".local", "bin", "opencode"),
		filepath.Join(home, ".local", "bin", "go"),
		filepath.Join(data, "applications", "org.opentsc.OMyAIPC.desktop"),
	} {
		if _, err := os.Lstat(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("inspect installed target %s: %v", path, err)
		} else if errors.Is(err, os.ErrNotExist) {
			t.Fatalf("installed target is missing: %s", path)
		}
	}
}
