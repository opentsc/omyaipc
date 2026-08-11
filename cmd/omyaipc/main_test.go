package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opentsc/omyaipc/internal/opencode"
	"golang.org/x/sys/unix"
)

func TestCLIInstallLifecycle(t *testing.T) {
	// Given
	fixture := newReleaseFixture("1.2.3", "1.2.3")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
	defer server.Close()
	manager, home, dataHome := newTestManager(t, server, client)

	// When
	code, stdout, stderr := executeCLI(t, manager, "install", "--version", "v1.2.3")

	// Then
	if code != 0 || stdout != fmt.Sprintf("installed 1.2.3 %s\n", fixture.digest) || stderr != "" {
		t.Fatalf("install = code %d stdout %q stderr %q", code, stdout, stderr)
	}
	root, current, previous, activation := managedPaths(dataHome, home)
	if binaryVersion(t, current) != "1.2.3" {
		t.Fatal("installed binary did not report its release version")
	}
	if _, err := os.Stat(previous); !os.IsNotExist(err) {
		t.Fatalf("previous = %v, want absent", err)
	}
	resolved, err := filepath.EvalSymlinks(activation)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != current {
		t.Fatalf("activation resolves to %q, want %q", resolved, current)
	}
	assertState(t, filepath.Join(root, "state.json"), "1.2.3", "")
}

func TestCLIInstallCreatesMissingUserBinAndUsesLatest(t *testing.T) {
	// Given
	fixture := newReleaseFixture("1.2.3", "1.2.3")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
	defer server.Close()
	manager, home, dataHome := newTestManager(t, server, client)
	userBin := filepath.Join(home, ".local", "bin")
	if err := os.RemoveAll(userBin); err != nil {
		t.Fatal(err)
	}

	// When
	code, stdout, stderr := executeCLI(t, manager, "install")

	// Then
	if code != 0 || stdout != fmt.Sprintf("installed 1.2.3 %s\n", fixture.digest) || stderr != "" {
		t.Fatalf("install = code %d stdout %q stderr %q", code, stdout, stderr)
	}
	info, err := os.Stat(userBin)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() || info.Mode().Perm() != 0o700 {
		t.Fatalf("user bin mode = dir:%t mode:%o, want dir:true mode:700", info.IsDir(), info.Mode().Perm())
	}
	_, current, _, activation := managedPaths(dataHome, home)
	if binaryVersion(t, current) != "1.2.3" {
		t.Fatal("installed binary did not report latest release version")
	}
	resolved, err := filepath.EvalSymlinks(activation)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != current {
		t.Fatalf("activation resolves to %q, want %q", resolved, current)
	}
}

func TestInstallReportsOrderedProgress(t *testing.T) {
	fixture := newReleaseFixture("1.2.3", "1.2.3")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
	defer server.Close()
	var events []opencode.Progress
	manager, _, _ := newTestManagerWithProgress(t, server, client, func(event opencode.Progress) {
		events = append(events, event)
	})

	if _, err := manager.Install(context.Background(), "1.2.3"); err != nil {
		t.Fatalf("install: %v", err)
	}

	wantCompleted := []string{"check", "fetch", "verify", "activate"}
	var completed []string
	for _, event := range events {
		if event.Status == "complete" {
			completed = append(completed, event.Stage)
		}
	}
	if fmt.Sprint(completed) != fmt.Sprint(wantCompleted) {
		t.Fatalf("completed stages = %v, want %v", completed, wantCompleted)
	}
	foundDownload := false
	for _, event := range events {
		if event.Stage == "fetch" && event.Status == "downloading" && event.Current > 0 && event.Total == int64(len(fixture.archive)) {
			foundDownload = true
		}
	}
	if !foundDownload {
		t.Fatalf("progress events did not include bounded download progress: %#v", events)
	}
}

func TestInspectInstallIsReadOnlyAndSurfacesBlockers(t *testing.T) {
	fixture := newReleaseFixture("1.2.3", "1.2.3")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
	defer server.Close()
	manager, home, dataHome := newTestManager(t, server, client)
	if err := manager.InspectInstall(); err != nil {
		t.Fatalf("clean inspect: %v", err)
	}
	root, _, _, activation := managedPaths(dataHome, home)
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("inspect created managed state: %v", err)
	}
	writeUserFile(t, activation, []byte("foreign"))
	if err := manager.InspectInstall(); !errors.Is(err, opencode.ErrSafety) {
		t.Fatalf("foreign activation inspect = %v, want ErrSafety", err)
	}
}

func TestLifecycleLockBlocksConcurrentOperation(t *testing.T) {
	fixture := newReleaseFixture("1.2.3", "1.2.3")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
	defer server.Close()
	manager, home, _ := newTestManager(t, server, client)
	if err := manager.InspectInstall(); err != nil {
		t.Fatalf("initial inspect: %v", err)
	}
	lockFile, err := os.OpenFile(filepath.Join(home, "lifecycle.lock"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer lockFile.Close()
	if err := unix.Flock(int(lockFile.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	defer unix.Flock(int(lockFile.Fd()), unix.LOCK_UN)

	if err := manager.InspectInstall(); !errors.Is(err, opencode.ErrSafety) || !strings.Contains(err.Error(), "another OpenCode lifecycle") {
		t.Fatalf("concurrent inspect = %v, want active lifecycle blocker", err)
	}
}

func TestCLIUpgradeThenRollback(t *testing.T) {
	// Given
	first := newReleaseFixture("1.0.0", "1.0.0")
	second := newReleaseFixture("2.0.0", "2.0.0")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.0.0": first, "2.0.0": second})
	defer server.Close()
	manager, home, dataHome := newTestManager(t, server, client)
	if code, _, stderr := executeCLI(t, manager, "install", "--version", "1.0.0"); code != 0 {
		t.Fatalf("initial install code=%d stderr=%q", code, stderr)
	}
	root, current, previous, _ := managedPaths(dataHome, home)

	// When
	upgradeCode, upgradeOut, upgradeErr := executeCLI(t, manager, "upgrade", "--version", "2.0.0")

	// Then
	if upgradeCode != 0 || upgradeOut != fmt.Sprintf("upgraded 2.0.0 %s\n", second.digest) || upgradeErr != "" {
		t.Fatalf("upgrade = code %d stdout %q stderr %q", upgradeCode, upgradeOut, upgradeErr)
	}
	gotPrevious := binaryVersion(t, previous)
	gotCurrent := binaryVersion(t, current)
	if gotPrevious != "1.0.0" || gotCurrent != "2.0.0" {
		t.Fatalf("upgrade did not preserve exactly one previous binary: previous=%q current=%q", gotPrevious, gotCurrent)
	}

	rollbackCode, rollbackOut, rollbackErr := executeCLI(t, manager, "rollback")
	if rollbackCode != 0 || rollbackOut != "rolled back to 1.0.0\n" || rollbackErr != "" {
		t.Fatalf("rollback = code %d stdout %q stderr %q", rollbackCode, rollbackOut, rollbackErr)
	}
	if binaryVersion(t, current) != "1.0.0" || binaryVersion(t, previous) != "2.0.0" {
		t.Fatal("rollback did not swap current and previous")
	}
	assertState(t, filepath.Join(root, "state.json"), "1.0.0", "2.0.0")
}

func TestCLIUninstallPreservesUserData(t *testing.T) {
	// Given
	fixture := newReleaseFixture("1.2.3", "1.2.3")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
	defer server.Close()
	manager, home, dataHome := newTestManager(t, server, client)
	customConfig := filepath.Join(home, "custom-opencode-config", "settings.json")
	paths := map[string][]byte{
		filepath.Join(dataHome, "opencode", "opencode.db"):               []byte("data"),
		filepath.Join(home, ".config", "opencode", "opencode.jsonc"):     []byte("config"),
		filepath.Join(home, ".local", "state", "opencode", "state.json"): []byte("state"),
		filepath.Join(home, ".cache", "opencode", "cache.db"):            []byte("cache"),
		customConfig: []byte("custom"),
	}
	for path, data := range paths {
		writeUserFile(t, path, data)
	}
	if code, _, stderr := executeCLI(t, manager, "install", "--version", "1.2.3"); code != 0 {
		t.Fatalf("install code=%d stderr=%q", code, stderr)
	}
	root, _, _, activation := managedPaths(dataHome, home)

	// When
	code, stdout, stderr := executeCLI(t, manager, "uninstall")

	// Then
	if code != 0 || stdout != "uninstalled\n" || stderr != "" {
		t.Fatalf("uninstall = code %d stdout %q stderr %q", code, stdout, stderr)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("managed root = %v, want absent", err)
	}
	if _, err := os.Lstat(activation); !os.IsNotExist(err) {
		t.Fatalf("activation = %v, want absent", err)
	}
	for path, data := range paths {
		sameBytes(t, path, data)
	}
}

func TestLifecycleRejectsUnsafeMutation(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, home string)
		want  string
	}{
		{name: "desktop", setup: func(t *testing.T, home string) { writeUserFile(t, filepath.Join(home, "desktop"), []byte("desktop")) }, want: "Desktop"},
		{name: "active process", setup: fakeActiveProcess, want: "active OpenCode"},
		{name: "unmanaged activation", setup: func(t *testing.T, home string) {
			writeUserFile(t, filepath.Join(home, ".local", "bin", "opencode"), []byte("foreign"))
		}, want: "activation"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			// Given
			fixture := newReleaseFixture("1.2.3", "1.2.3")
			server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
			defer server.Close()
			manager, home, _ := newTestManager(t, server, client)
			testCase.setup(t, home)

			// When
			code, _, stderr := executeCLI(t, manager, "install", "--version", "1.2.3")

			// Then
			if code != 3 || !strings.Contains(stderr, testCase.want) {
				t.Fatalf("blocked install = code %d stderr %q", code, stderr)
			}
		})
	}

	for _, testCase := range []struct {
		name    string
		fixture releaseFixture
	}{
		{name: "checksum mismatch", fixture: func() releaseFixture {
			result := newReleaseFixture("1.2.3", "1.2.3")
			result.digest = "sha256:" + strings.Repeat("0", 64)
			return result
		}()},
		{name: "archive shape mismatch", fixture: func() releaseFixture {
			result := newReleaseFixture("1.2.3", "1.2.3")
			result.archive = makeArchive("1.2.3", true)
			return result
		}()},
		{name: "binary version mismatch", fixture: newReleaseFixture("1.2.3", "9.9.9")},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			// Given
			server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": testCase.fixture})
			defer server.Close()
			manager, _, _ := newTestManager(t, server, client)

			// When
			code, _, stderr := executeCLI(t, manager, "install", "--version", "1.2.3")

			// Then
			if code != 1 || stderr == "" {
				t.Fatalf("invalid release = code %d stderr %q", code, stderr)
			}
		})
	}
}

func TestCLIUsageSubprocess(t *testing.T) {
	if os.Getenv("OMYAIPC_USAGE_CHILD") == "1" {
		os.Exit(run(context.Background(), nil, os.Stdout, os.Stderr, nil))
	}
	// Given
	command := exec.Command(os.Args[0], "-test.run=TestCLIUsageSubprocess")
	command.Env = append(os.Environ(), "OMYAIPC_USAGE_CHILD=1")

	// When
	output, err := command.CombinedOutput()

	// Then
	if err == nil {
		t.Fatal("usage subprocess unexpectedly succeeded")
	}
	exitError, ok := err.(*exec.ExitError)
	if !ok || exitError.ExitCode() != 2 {
		t.Fatalf("usage subprocess error = %v, output=%q", err, output)
	}
	if !bytes.Contains(output, []byte("usage: omyaipc")) {
		t.Fatalf("usage output = %q", output)
	}
}

func executeCLI(t *testing.T, manager *opencode.Manager, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), args, &stdout, &stderr, manager)
	return code, stdout.String(), stderr.String()
}

func fakeActiveProcess(t *testing.T, home string) {
	t.Helper()
	pidRoot := filepath.Join(home, "proc", "4242")
	if err := os.MkdirAll(pidRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	status := fmt.Sprintf("Name:\topencode\nUid:\t%d\t%d\t%d\t%d\n", os.Getuid(), os.Getuid(), os.Getuid(), os.Getuid())
	writeUserFile(t, filepath.Join(pidRoot, "status"), []byte(status))
	if err := os.Symlink("/usr/bin/opencode", filepath.Join(pidRoot, "exe")); err != nil {
		t.Fatal(err)
	}
}
