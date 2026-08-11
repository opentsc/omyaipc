package gotoolchain

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallLatestStableToolchain(t *testing.T) {
	archive := fixtureArchive(t, map[string]fixtureFile{
		"go/":          {mode: 0o755, directory: true},
		"go/bin/":      {mode: 0o755, directory: true},
		"go/bin/go":    {mode: 0o755, content: "#!/bin/sh\nprintf 'go version go1.26.5 linux/amd64\\n'\n"},
		"go/bin/gofmt": {mode: 0o755, content: "#!/bin/sh\nexit 0\n"},
	})
	digest := sha256.Sum256(archive)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/dl/":
			fmt.Fprintf(response, `[{"version":"go1.26.5","stable":true,"files":[{"filename":"go1.26.5.linux-amd64.tar.gz","os":"linux","arch":"amd64","version":"go1.26.5","sha256":"%s","size":%d,"kind":"archive"}]}]`, hex.EncodeToString(digest[:]), len(archive))
		case "/dl/go1.26.5.linux-amd64.tar.gz":
			response.Header().Set("Content-Length", fmt.Sprint(len(archive)))
			_, _ = response.Write(archive)
		default:
			http.NotFound(response, request)
		}
	}))
	defer server.Close()

	root := t.TempDir()
	home := filepath.Join(root, "home")
	data := filepath.Join(root, "data")
	runtimeRoot := filepath.Join(root, "runtime")
	for _, directory := range []string{home, data, runtimeRoot} {
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	manager, err := New(Config{Home: home, DataHome: data, BaseURL: server.URL, HTTPClient: server.Client(), LockPath: filepath.Join(runtimeRoot, "go.lock")})
	if err != nil {
		t.Fatal(err)
	}
	manager.platformCheck = func() error { return nil }
	result, err := manager.Install(context.Background())
	if err != nil {
		t.Fatalf("install Go: %v", err)
	}
	if result.Version != "go1.26.5" || result.Digest != "sha256:"+hex.EncodeToString(digest[:]) {
		t.Fatalf("result = %#v", result)
	}
	for _, path := range []string{manager.ActivationPath(), filepath.Join(home, ".local", "bin", "gofmt")} {
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("activation %s is not a symlink: %v", path, err)
		}
	}
	if err := manager.InspectInstall(); err == nil || !strings.Contains(err.Error(), "managed Go toolchain") {
		t.Fatalf("reinstall was not blocked: %v", err)
	}
}

func TestExtractArchiveRejectsTraversal(t *testing.T) {
	archive := fixtureArchive(t, map[string]fixtureFile{"../escape": {mode: 0o644, content: "bad"}})
	root := t.TempDir()
	archivePath := filepath.Join(root, "go.tar.gz")
	if err := os.WriteFile(archivePath, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := extractArchive(archivePath, root); err == nil || !strings.Contains(err.Error(), "unsafe path") {
		t.Fatalf("traversal archive error = %v", err)
	}
}

func TestExtractArchiveAllowsChildDirectoryBeforeParent(t *testing.T) {
	archive := fixtureArchiveOrdered(t, []fixtureEntry{
		{name: "go/bin/", file: fixtureFile{mode: 0o755, directory: true}},
		{name: "go/", file: fixtureFile{mode: 0o755, directory: true}},
		{name: "go/bin/go", file: fixtureFile{mode: 0o755, content: "binary"}},
	})
	root := t.TempDir()
	archivePath := filepath.Join(root, "go.tar.gz")
	if err := os.WriteFile(archivePath, archive, 0o600); err != nil {
		t.Fatal(err)
	}
	goRoot, err := extractArchive(archivePath, root)
	if err != nil {
		t.Fatalf("extract child-first archive: %v", err)
	}
	if _, err := os.Stat(filepath.Join(goRoot, "bin", "go")); err != nil {
		t.Fatalf("extracted Go binary: %v", err)
	}
}

type fixtureFile struct {
	mode      int64
	content   string
	directory bool
}

type fixtureEntry struct {
	name string
	file fixtureFile
}

func fixtureArchive(t *testing.T, files map[string]fixtureFile) []byte {
	t.Helper()
	entries := make([]fixtureEntry, 0, len(files))
	for name, file := range files {
		entries = append(entries, fixtureEntry{name: name, file: file})
	}
	return fixtureArchiveOrdered(t, entries)
}

func fixtureArchiveOrdered(t *testing.T, entries []fixtureEntry) []byte {
	t.Helper()
	var output bytes.Buffer
	gzipWriter := gzip.NewWriter(&output)
	tarWriter := tar.NewWriter(gzipWriter)
	for _, entry := range entries {
		name, file := entry.name, entry.file
		typeFlag := byte(tar.TypeReg)
		size := int64(len(file.content))
		if file.directory {
			typeFlag = tar.TypeDir
			size = 0
		}
		header := &tar.Header{Name: name, Mode: file.mode, Size: size, Typeflag: typeFlag}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if size > 0 {
			if _, err := tarWriter.Write([]byte(file.content)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}
