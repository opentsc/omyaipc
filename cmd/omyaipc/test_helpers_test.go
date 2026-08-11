package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opentsc/omyaipc/internal/opencode"
)

type releaseFixture struct {
	version       string
	binaryVersion string
	archive       []byte
	digest        string
}

func newReleaseFixture(version, binaryVersion string) releaseFixture {
	archive := makeArchive(binaryVersion, false)
	sum := sha256.Sum256(archive)
	return releaseFixture{version: version, binaryVersion: binaryVersion, archive: archive, digest: "sha256:" + hex.EncodeToString(sum[:])}
}

func makeArchive(version string, invalid bool) []byte {
	var body bytes.Buffer
	gz := gzip.NewWriter(&body)
	tarWriter := tar.NewWriter(gz)
	if invalid {
		_ = tarWriter.WriteHeader(&tar.Header{Name: "extra", Mode: 0o755, Size: 1})
		_, _ = tarWriter.Write([]byte("x"))
	} else {
		script := []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then printf '%s\\n' '" + version + "'; fi\n")
		_ = tarWriter.WriteHeader(&tar.Header{Name: "opencode", Mode: 0o755, Size: int64(len(script))})
		_, _ = tarWriter.Write(script)
	}
	_ = tarWriter.Close()
	_ = gz.Close()
	return body.Bytes()
}

func newReleaseServer(t *testing.T, fixtures map[string]releaseFixture) (*httptest.Server, *http.Client) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		version := ""
		switch {
		case request.URL.Path == "/repos/anomalyco/opencode/releases/latest":
			version = "1.2.3"
		case strings.HasPrefix(request.URL.Path, "/repos/anomalyco/opencode/releases/tags/v"):
			version = strings.TrimPrefix(request.URL.Path, "/repos/anomalyco/opencode/releases/tags/v")
		case strings.HasPrefix(request.URL.Path, "/download/v"):
			version = strings.TrimSuffix(strings.TrimPrefix(request.URL.Path, "/download/v"), "/opencode-linux-x64.tar.gz")
		}
		fixture, ok := fixtures[version]
		if !ok {
			http.NotFound(writer, request)
			return
		}
		if strings.HasPrefix(request.URL.Path, "/download/") {
			writer.Header().Set("Content-Length", fmt.Sprintf("%d", len(fixture.archive)))
			_, _ = writer.Write(fixture.archive)
			return
		}
		_ = json.NewEncoder(writer).Encode(struct {
			TagName string `json:"tag_name"`
			Assets  []struct {
				Name               string `json:"name"`
				Size               int64  `json:"size"`
				Digest             string `json:"digest"`
				BrowserDownloadURL string `json:"browser_download_url"`
			} `json:"assets"`
		}{
			TagName: "v" + fixture.version,
			Assets: []struct {
				Name               string `json:"name"`
				Size               int64  `json:"size"`
				Digest             string `json:"digest"`
				BrowserDownloadURL string `json:"browser_download_url"`
			}{
				{Name: "opencode-linux-x64.tar.gz", Size: int64(len(fixture.archive)), Digest: fixture.digest, BrowserDownloadURL: "https://github.com/anomalyco/opencode/releases/download/v" + fixture.version + "/opencode-linux-x64.tar.gz"},
			},
		})
	}))
	base, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	transport := rewriteGitHubTransport{base: base, next: http.DefaultTransport}
	return server, &http.Client{Transport: transport}
}

type rewriteGitHubTransport struct {
	base *url.URL
	next http.RoundTripper
}

func (transport rewriteGitHubTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host == "github.com" || request.URL.Host == "objects.githubusercontent.com" || request.URL.Host == "release-assets.githubusercontent.com" {
		cloned := request.Clone(request.Context())
		cloned.URL = transport.base.ResolveReference(&url.URL{
			Path:     "/download/" + strings.TrimPrefix(request.URL.Path, "/anomalyco/opencode/releases/download/"),
			RawQuery: request.URL.RawQuery,
		})
		request = cloned
	}
	return transport.next.RoundTrip(request)
}

func newTestManager(t *testing.T, server *httptest.Server, client *http.Client) (*opencode.Manager, string, string) {
	return newTestManagerWithProgress(t, server, client, nil)
}

func newTestManagerWithProgress(t *testing.T, server *httptest.Server, client *http.Client, progress func(opencode.Progress)) (*opencode.Manager, string, string) {
	t.Helper()
	home := t.TempDir()
	dataHome := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "proc"), 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := opencode.New(opencode.Config{
		Home:        home,
		DataHome:    dataHome,
		APIBase:     server.URL,
		HTTPClient:  client,
		ProcRoot:    filepath.Join(home, "proc"),
		DesktopPath: filepath.Join(home, "desktop"),
		LockPath:    filepath.Join(home, "lifecycle.lock"),
		Progress:    progress,
	})
	if err != nil {
		t.Fatal(err)
	}
	return manager, home, dataHome
}

func managedPaths(dataHome, home string) (string, string, string, string) {
	root := filepath.Join(dataHome, "omyaipc", "opencode")
	return root, filepath.Join(root, "current", "opencode"), filepath.Join(root, "previous", "opencode"), filepath.Join(home, ".local", "bin", "opencode")
}

func binaryVersion(t *testing.T, path string) string {
	t.Helper()
	output, err := execCommand(path, "--version")
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(output)
}

func execCommand(path string, args ...string) (string, error) {
	command := exec.Command(path, args...)
	output, err := command.CombinedOutput()
	return string(output), err
}

func assertState(t *testing.T, path, current, previous string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var state struct {
		Current  string `json:"current"`
		Previous string `json:"previous"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatal(err)
	}
	if state.Current != current || state.Previous != previous {
		t.Fatalf("state = %#v, want current=%q previous=%q", state, current, previous)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("state mode = %o, want 600", info.Mode().Perm())
	}
}

func writeUserFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func sameBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s changed", path)
	}
}
