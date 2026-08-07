package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opentsc/omyaipc/internal/opencode"
)

func TestCLIInstallWorksWithFreshDefaultHome(t *testing.T) {
	// Given
	fixture := newReleaseFixture("1.2.3", "1.2.3")
	server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": fixture})
	defer server.Close()
	home := t.TempDir()
	if err := os.Chmod(home, 0o755); err != nil {
		t.Fatal(err)
	}
	procRoot := filepath.Join(home, "proc")
	if err := os.Mkdir(procRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	dataHome := filepath.Join(home, ".local", "share")
	if _, err := os.Lstat(dataHome); !os.IsNotExist(err) {
		t.Fatalf("default data home before install = %v, want absent", err)
	}
	manager, err := opencode.New(opencode.Config{
		Home:        home,
		APIBase:     server.URL,
		HTTPClient:  client,
		ProcRoot:    procRoot,
		DesktopPath: filepath.Join(home, "desktop"),
	})
	if err != nil {
		t.Fatal(err)
	}

	// When
	code, stdout, stderr := executeCLI(t, manager, "install")

	// Then
	if code != 0 || stdout != fmt.Sprintf("installed 1.2.3 %s\n", fixture.digest) || stderr != "" {
		t.Fatalf("install = code %d stdout %q stderr %q", code, stdout, stderr)
	}
	root, current, previous, activation := managedPaths(dataHome, home)
	assertRealDirectory(t, dataHome)
	assertRealDirectory(t, root)
	if binaryVersion(t, current) != "1.2.3" {
		t.Fatal("installed binary did not report its latest release version")
	}
	if _, err := os.Lstat(previous); !os.IsNotExist(err) {
		t.Fatalf("previous = %v, want absent", err)
	}
	activationTarget, err := os.Readlink(activation)
	if err != nil {
		t.Fatal(err)
	}
	if activationTarget != current {
		t.Fatalf("activation target = %q, want %q", activationTarget, current)
	}
	assertState(t, filepath.Join(root, "state.json"), "1.2.3", "")
	homeInfo, err := os.Stat(home)
	if err != nil {
		t.Fatal(err)
	}
	if homeInfo.Mode().Perm() != 0o755 {
		t.Fatalf("existing HOME mode = %o, want unchanged 755", homeInfo.Mode().Perm())
	}
}

func TestCLIInstallFailedReleaseLeavesNoManagedArtifacts(t *testing.T) {
	tests := []struct {
		name    string
		fixture releaseFixture
	}{
		{name: "checksum", fixture: func() releaseFixture {
			fixture := newReleaseFixture("1.2.3", "1.2.3")
			fixture.digest = "sha256:" + strings.Repeat("0", 64)
			return fixture
		}()},
		{name: "archive", fixture: func() releaseFixture {
			archive := makeArchive("1.2.3", true)
			fixture := newReleaseFixture("1.2.3", "1.2.3")
			fixture.archive = archive
			fixture.digest = digestFor(archive)
			return fixture
		}()},
		{name: "version", fixture: newReleaseFixture("1.2.3", "9.9.9")},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Given
			server, client := newReleaseServer(t, map[string]releaseFixture{"1.2.3": testCase.fixture})
			defer server.Close()
			manager, home, dataHome := newTestManager(t, server, client)
			root, _, _, _ := managedPaths(dataHome, home)

			// When
			code, _, stderr := executeCLI(t, manager, "install", "--version", "1.2.3")

			// Then
			if code != 1 || stderr == "" {
				t.Fatalf("invalid release = code %d stderr %q", code, stderr)
			}
			if _, err := os.Lstat(root); !os.IsNotExist(err) {
				t.Fatalf("managed root after failed %s release = %v, want absent", testCase.name, err)
			}
			entries, err := os.ReadDir(dataHome)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if entry.Name() == "omyaipc" || strings.HasPrefix(entry.Name(), ".stage-") {
					t.Fatalf("managed artifact after failed %s release: %s", testCase.name, entry.Name())
				}
			}
			assertRealDirectory(t, dataHome)
		})
	}
}

func TestLifecycleRejectsNestedManagedSymlinksBeforeNetworkOrWrite(t *testing.T) {
	tests := []struct {
		operation string
		nested    string
	}{
		{operation: "install", nested: "current"},
		{operation: "install", nested: "previous"},
		{operation: "upgrade", nested: "current"},
		{operation: "upgrade", nested: "previous"},
		{operation: "rollback", nested: "current"},
		{operation: "rollback", nested: "previous"},
		{operation: "uninstall", nested: "current"},
		{operation: "uninstall", nested: "previous"},
	}
	for _, testCase := range tests {
		t.Run(testCase.operation+"-"+testCase.nested, func(t *testing.T) {
			// Given
			home := t.TempDir()
			dataHome := t.TempDir()
			procRoot := filepath.Join(home, "proc")
			if err := os.Mkdir(procRoot, 0o700); err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(dataHome, "omyaipc", "opencode")
			if err := os.MkdirAll(root, 0o700); err != nil {
				t.Fatal(err)
			}
			outside := filepath.Join(t.TempDir(), "outside")
			if err := os.Mkdir(outside, 0o700); err != nil {
				t.Fatal(err)
			}
			sentinel := filepath.Join(outside, "sentinel.txt")
			original := []byte("outside sentinel must remain unchanged")
			if err := os.WriteFile(sentinel, original, 0o600); err != nil {
				t.Fatal(err)
			}
			nestedPath := filepath.Join(root, testCase.nested)
			if err := os.Symlink(outside, nestedPath); err != nil {
				t.Fatal(err)
			}
			manager, err := opencode.New(opencode.Config{
				Home:        home,
				DataHome:    dataHome,
				APIBase:     "https://api.github.com",
				HTTPClient:  &http.Client{Transport: rejectNetworkTransport{}},
				ProcRoot:    procRoot,
				DesktopPath: filepath.Join(home, "desktop"),
			})
			if err != nil {
				t.Fatal(err)
			}

			// When
			var operationErr error
			switch testCase.operation {
			case "install":
				_, operationErr = manager.Install(context.Background(), "1.2.3")
			case "upgrade":
				_, operationErr = manager.Upgrade(context.Background(), "1.2.3")
			case "rollback":
				_, operationErr = manager.Rollback(context.Background())
			case "uninstall":
				operationErr = manager.Uninstall(context.Background())
			}

			// Then
			if !errors.Is(operationErr, opencode.ErrSafety) {
				t.Fatalf("%s with nested %s = %v, want ErrSafety", testCase.operation, testCase.nested, operationErr)
			}
			sameBytes(t, sentinel, original)
			if _, err := os.Lstat(filepath.Join(outside, "opencode")); !os.IsNotExist(err) {
				t.Fatalf("outside binary after %s with nested %s = %v, want absent", testCase.operation, testCase.nested, err)
			}
			info, err := os.Lstat(nestedPath)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("nested %s was replaced", testCase.nested)
			}
		})
	}
}

type rejectNetworkTransport struct{}

func (rejectNetworkTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("network call reached nested symlink test")
}

func digestFor(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func assertRealDirectory(t *testing.T, path string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("%s is not a real directory", path)
	}
}
