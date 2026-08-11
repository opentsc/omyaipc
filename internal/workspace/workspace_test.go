package workspace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestInstallCopiesVerifiedWorkspaceAndCreatesLaunchers(t *testing.T) {
	manager := fixtureManager(t)
	var progress []Progress
	manager.progress = func(event Progress) { progress = append(progress, event) }
	if state := manager.InstallationState(); state != StateAbsent {
		t.Fatalf("initial installation state = %q", state)
	}
	fingerprint, err := manager.InspectInstall()
	if err != nil {
		t.Fatalf("inspect workspace install: %v", err)
	}
	result, err := manager.Install(context.Background(), fingerprint)
	if err != nil {
		t.Fatalf("install workspace: %v", err)
	}
	if result.Workspace != manager.workspace {
		t.Fatalf("workspace = %q, want %q", result.Workspace, manager.workspace)
	}
	if state := manager.InstallationState(); state != StateInstalled {
		t.Fatalf("completed installation state = %q", state)
	}
	foundFileProgress := false
	for _, event := range progress {
		if event.Stage == "copy" && event.Item == "README.md" && event.Total > 0 {
			foundFileProgress = true
		}
	}
	if !foundFileProgress {
		t.Fatalf("progress omitted current payload file: %#v", progress)
	}
	readme, err := os.ReadFile(filepath.Join(manager.workspace, "README.md"))
	if err != nil || string(readme) != "# OMyAIPC\n" {
		t.Fatalf("installed README = %q, err = %v", readme, err)
	}
	launcher, err := os.ReadFile(manager.launcher)
	if err != nil || !strings.Contains(string(launcher), manager.opencodePath) || !strings.Contains(string(launcher), manager.workspace) {
		t.Fatalf("launcher = %q, err = %v", launcher, err)
	}
	desktop, err := os.ReadFile(manager.desktop)
	if err != nil || !strings.Contains(string(desktop), "Name=OMyAIPC") {
		t.Fatalf("desktop entry = %q, err = %v", desktop, err)
	}
	if !strings.Contains(string(desktop), "Categories=Development;\n") || strings.Contains(string(desktop), "Categories=Development;Utility;") {
		t.Fatalf("desktop entry does not use one main category: %q", desktop)
	}
	wantIcon := "Icon=" + filepath.Join(manager.workspace, "cmd", "installer", "frontend", "dist", "icon.png")
	if !strings.Contains(string(desktop), wantIcon) || strings.Contains(string(desktop), `Icon="`) {
		t.Fatalf("desktop icon is not an unquoted absolute path: %q", desktop)
	}
	if _, err := manager.InspectInstall(); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("second install inspection = %v", err)
	}
}

func TestCustomInstallCreatesOMyAIPCChildAndIsDiscovered(t *testing.T) {
	manager := fixtureManager(t)
	parent := filepath.Join(t.TempDir(), "chosen parent")
	if err := os.Mkdir(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	target, err := manager.WorkspaceForParent(parent)
	if err != nil {
		t.Fatalf("resolve selected directory: %v", err)
	}
	if target != filepath.Join(parent, "OMyAIPC") {
		t.Fatalf("custom target = %q", target)
	}
	scoped, err := manager.WithWorkspace(target)
	if err != nil {
		t.Fatalf("scope workspace: %v", err)
	}
	fingerprint, err := scoped.InspectInstall()
	if err != nil {
		t.Fatalf("inspect custom install: %v", err)
	}
	result, err := scoped.Install(context.Background(), fingerprint)
	if err != nil {
		t.Fatalf("install custom workspace: %v", err)
	}
	if result.Workspace != target {
		t.Fatalf("installed workspace = %q, want %q", result.Workspace, target)
	}
	if _, err := os.Stat(filepath.Join(target, "README.md")); err != nil {
		t.Fatalf("custom workspace content: %v", err)
	}
	if state := manager.InstallationState(); state != StateInstalled {
		t.Fatalf("discovered custom installation state = %q", state)
	}
	desktop, err := os.ReadFile(manager.desktop)
	if err != nil {
		t.Fatal(err)
	}
	marker := "X-OMyAIPC-Workspace=" + url.QueryEscape(target)
	if !strings.Contains(string(desktop), marker) {
		t.Fatalf("desktop entry omitted custom workspace marker: %q", desktop)
	}
	if validator, err := exec.LookPath("desktop-file-validate"); err == nil {
		if output, err := exec.Command(validator, manager.desktop).CombinedOutput(); err != nil || len(output) != 0 {
			t.Fatalf("custom desktop entry validation = %v, %s", err, output)
		}
	}
}

func TestWorkspaceForParentRejectsMissingDirectory(t *testing.T) {
	manager := fixtureManager(t)
	if _, err := manager.WorkspaceForParent(filepath.Join(t.TempDir(), "missing")); err == nil || !strings.Contains(err.Error(), "selected installation directory is invalid") {
		t.Fatalf("missing selected directory error = %v", err)
	}
}

func TestCustomInstallPreviewRejectsUnwritableParent(t *testing.T) {
	manager := fixtureManager(t)
	parent := filepath.Join(t.TempDir(), "read-only")
	if err := os.Mkdir(parent, 0o500); err != nil {
		t.Fatal(err)
	}
	if unix.Access(parent, unix.W_OK|unix.X_OK) == nil {
		t.Skip("current user can write a mode-0500 fixture")
	}
	target, err := manager.WorkspaceForParent(parent)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := manager.WithWorkspace(target)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scoped.InspectInstall(); err == nil || !strings.Contains(err.Error(), "not writable") {
		t.Fatalf("unwritable selected directory error = %v", err)
	}
}

func TestInstallationStateReportsPartialTargets(t *testing.T) {
	manager := fixtureManager(t)
	if err := os.MkdirAll(filepath.Dir(manager.launcher), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manager.launcher, []byte("fixture\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if state := manager.InstallationState(); state != StatePartial {
		t.Fatalf("partial installation state = %q", state)
	}
}

func TestInstallationStateReportsDriftForLookalikeCompleteTargets(t *testing.T) {
	manager := fixtureManager(t)
	if err := os.MkdirAll(manager.workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(manager.launcher), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manager.launcher, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(manager.desktop), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manager.desktop, []byte("[Desktop Entry]\nType=Application\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if state := manager.InstallationState(); state != StateDrifted {
		t.Fatalf("lookalike installation state = %q, want %q", state, StateDrifted)
	}
}

func TestInstallationStateDetectsInstalledTargetDrift(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *Manager)
	}{
		{
			name: "workspace digest",
			mutate: func(t *testing.T, manager *Manager) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(manager.workspace, "README.md"), []byte("tampered\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "workspace extra file",
			mutate: func(t *testing.T, manager *Manager) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(manager.workspace, "extra.txt"), []byte("unexpected\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "launcher content",
			mutate: func(t *testing.T, manager *Manager) {
				t.Helper()
				if err := os.WriteFile(manager.launcher, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "desktop content",
			mutate: func(t *testing.T, manager *Manager) {
				t.Helper()
				if err := os.WriteFile(manager.desktop, []byte("[Desktop Entry]\nType=Application\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			manager := fixtureManager(t)
			fingerprint, err := manager.InspectInstall()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := manager.Install(context.Background(), fingerprint); err != nil {
				t.Fatal(err)
			}
			test.mutate(t, manager)
			if state := manager.InstallationState(); state != StateDrifted {
				t.Fatalf("drifted installation state = %q, want %q", state, StateDrifted)
			}
		})
	}
}

func TestInspectRejectsTamperedPayload(t *testing.T) {
	manager := fixtureManager(t)
	if err := os.WriteFile(filepath.Join(manager.payloadRoot, "README.md"), []byte("tampered\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.InspectInstall(); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("tampered payload inspection = %v", err)
	}
}

func TestInspectRejectsPayloadSymlink(t *testing.T) {
	manager := fixtureManager(t)
	readme := filepath.Join(manager.payloadRoot, "README.md")
	if err := os.Remove(readme); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(manager.manifestPath, readme); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.InspectInstall(); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("symlink payload inspection = %v", err)
	}
}

func TestInspectRejectsPayloadModeChange(t *testing.T) {
	manager := fixtureManager(t)
	if err := os.Chmod(filepath.Join(manager.payloadRoot, "README.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.InspectInstall(); err == nil || !strings.Contains(err.Error(), "mode mismatch") {
		t.Fatalf("changed payload mode inspection = %v", err)
	}
}

func TestInstallRejectsPayloadChangedAfterPreview(t *testing.T) {
	manager := fixtureManager(t)
	fingerprint, err := manager.InspectInstall()
	if err != nil {
		t.Fatal(err)
	}
	readmePath := filepath.Join(manager.payloadRoot, "README.md")
	oldContent, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatal(err)
	}
	newContent := []byte("# Changed OMyAIPC\n")
	if err := os.WriteFile(readmePath, newContent, 0o644); err != nil {
		t.Fatal(err)
	}
	oldDigest := sha256.Sum256(oldContent)
	newDigest := sha256.Sum256(newContent)
	manifest, err := os.ReadFile(manager.manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(manifest), hex.EncodeToString(oldDigest[:]), hex.EncodeToString(newDigest[:]), 1)
	if err := os.WriteFile(manager.manifestPath, []byte(updated), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Install(context.Background(), fingerprint); err == nil || !strings.Contains(err.Error(), "changed after preview") {
		t.Fatalf("changed payload install = %v", err)
	}
}

func TestPackagedPayloadInstallsAsPublicWorkspace(t *testing.T) {
	packageRoot := os.Getenv("OMYAIPC_TEST_INSTALLER_PACKAGE")
	if packageRoot == "" {
		t.Skip("packaged installer path not provided")
	}
	root := t.TempDir()
	setFixtureCommands(t, root)
	manager, err := New(Config{
		Home:         filepath.Join(root, "home"),
		DataHome:     filepath.Join(root, "data"),
		PayloadRoot:  filepath.Join(packageRoot, "resources", "payload"),
		ManifestPath: filepath.Join(packageRoot, "resources", "payload-manifest.sha256"),
		LockPath:     filepath.Join(root, "install.lock"),
	})
	if err != nil {
		t.Fatal(err)
	}
	manager.platformCheck = func() error { return nil }
	fingerprint, err := manager.InspectInstall()
	if err != nil {
		t.Fatalf("inspect packaged workspace: %v", err)
	}
	if _, err := manager.Install(context.Background(), fingerprint); err != nil {
		t.Fatalf("install packaged workspace: %v", err)
	}
	for _, required := range []string{
		"README.md",
		"AGENTS.md",
		".opencode/skills/omyaipc-maintenance/SKILL.md",
		".agents/skills/omyaipc-maintenance/SKILL.md",
		".claude/skills/omyaipc-maintenance/SKILL.md",
	} {
		if info, err := os.Lstat(filepath.Join(manager.workspace, filepath.FromSlash(required))); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("installed workspace omitted %s", required)
		}
	}
	for _, forbidden := range []string{"inventory.md", "logs", ".evidence", "private-state"} {
		if _, err := os.Lstat(filepath.Join(manager.workspace, forbidden)); !os.IsNotExist(err) {
			t.Fatalf("installed workspace contains private path %s", forbidden)
		}
	}
}

func TestPackagedPayloadInstallsInSelectedParent(t *testing.T) {
	packageRoot := os.Getenv("OMYAIPC_TEST_INSTALLER_PACKAGE")
	if packageRoot == "" {
		t.Skip("packaged installer path not provided")
	}
	root := t.TempDir()
	setFixtureCommands(t, root)
	manager, err := New(Config{
		Home:         filepath.Join(root, "home"),
		DataHome:     filepath.Join(root, "data"),
		PayloadRoot:  filepath.Join(packageRoot, "resources", "payload"),
		ManifestPath: filepath.Join(packageRoot, "resources", "payload-manifest.sha256"),
		LockPath:     filepath.Join(root, "install.lock"),
	})
	if err != nil {
		t.Fatal(err)
	}
	manager.platformCheck = func() error { return nil }
	selectedParent := filepath.Join(root, "selected-parent")
	if err := os.Mkdir(selectedParent, 0o700); err != nil {
		t.Fatal(err)
	}
	target, err := manager.WorkspaceForParent(selectedParent)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := manager.WithWorkspace(target)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := scoped.InspectInstall()
	if err != nil {
		t.Fatalf("inspect selected packaged workspace: %v", err)
	}
	result, err := scoped.Install(context.Background(), fingerprint)
	if err != nil {
		t.Fatalf("install selected packaged workspace: %v", err)
	}
	if result.Workspace != filepath.Join(selectedParent, "OMyAIPC") {
		t.Fatalf("workspace = %q", result.Workspace)
	}
	if _, err := os.Stat(filepath.Join(result.Workspace, "README.md")); err != nil {
		t.Fatalf("selected packaged workspace: %v", err)
	}
	if _, err := os.Stat(manager.defaultWorkspace); !os.IsNotExist(err) {
		t.Fatalf("default workspace was unexpectedly created: %v", err)
	}
	if state := manager.InstallationState(); state != StateInstalled {
		t.Fatalf("selected packaged installation state = %q", state)
	}
}

func fixtureManager(t *testing.T) *Manager {
	t.Helper()
	root := t.TempDir()
	setFixtureCommands(t, root)
	payload := filepath.Join(root, "payload")
	files := map[string]string{
		"README.md":                                     "# OMyAIPC\n",
		"cmd/installer/frontend/dist/icon.png":          "fixture-png\n",
		".opencode/skills/omyaipc-maintenance/SKILL.md": "fixture\n",
	}
	var manifest strings.Builder
	for relative, content := range files {
		path := filepath.Join(payload, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256([]byte(content))
		manifest.WriteString(hex.EncodeToString(digest[:]) + " 0644  " + relative + "\n")
	}
	manifestPath := filepath.Join(root, "payload-manifest.sha256")
	if err := os.WriteFile(manifestPath, []byte(manifest.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	manager, err := New(Config{
		Home:         filepath.Join(root, "home"),
		DataHome:     filepath.Join(root, "data"),
		PayloadRoot:  payload,
		ManifestPath: manifestPath,
		LockPath:     filepath.Join(root, "install.lock"),
	})
	if err != nil {
		t.Fatal(err)
	}
	manager.platformCheck = func() error { return nil }
	return manager
}

func setFixtureCommands(t *testing.T, root string) {
	t.Helper()
	bin := filepath.Join(root, "fixture-bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	commands := map[string]string{
		"opencode": "#!/bin/sh\nexit 0\n",
		"go":       "#!/bin/sh\nexit 0\n",
		"getconf":  "#!/bin/sh\nprintf 'glibc 2.39\\n'\n",
	}
	for name, content := range commands {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}
