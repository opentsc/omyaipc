package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opentsc/omyaipc/internal/opencode"
)

func TestInstallRejectsResidualManagedArtifactsBeforeStaging(t *testing.T) {
	tests := []struct {
		name string
		path func(string, string) string
		want string
	}{
		{name: "current", path: func(root, _ string) string { return filepath.Join(root, "current", "opencode") }, want: "install requires no managed current"},
		{name: "previous", path: func(root, _ string) string { return filepath.Join(root, "previous", "opencode") }, want: "install requires no managed previous"},
		{name: "state", path: func(root, _ string) string { return filepath.Join(root, "state.json") }, want: "install requires no managed state"},
		{name: "activation", path: func(_, home string) string { return filepath.Join(home, ".local", "bin", "opencode") }, want: "activation"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			// Given
			home := t.TempDir()
			dataHome := t.TempDir()
			procRoot := filepath.Join(home, "proc")
			if err := os.Mkdir(procRoot, 0o700); err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(dataHome, "omyaipc", "opencode")
			residual := testCase.path(root, home)
			writeUserFile(t, residual, []byte("residual"))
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
			code, stdout, stderr := executeCLI(t, manager, "install", "--version", "1.2.3")

			// Then
			if code != 3 || stdout != "" || !strings.Contains(stderr, testCase.want) {
				t.Fatalf("install with residual %s = code %d stdout %q stderr %q, want safety exit 3 with %q", testCase.name, code, stdout, stderr, testCase.want)
			}
			if !strings.Contains(stderr, opencode.ErrSafety.Error()) {
				t.Fatalf("install with residual %s stderr %q does not expose safety classification", testCase.name, stderr)
			}
			if _, err := os.Lstat(residual); err != nil {
				t.Fatalf("residual %s = %v, want preserved", testCase.name, err)
			}
		})
	}
}
