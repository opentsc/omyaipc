package opencode

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestNewAppliesConfiguredProxy(t *testing.T) {
	proxyURL, err := url.Parse("http://proxy.example:8080")
	if err != nil {
		t.Fatal(err)
	}
	manager, err := New(Config{
		Home:     filepath.Join(t.TempDir(), "home"),
		DataHome: filepath.Join(t.TempDir(), "data"),
		Proxy:    http.ProxyURL(proxyURL),
	})
	if err != nil {
		t.Fatal(err)
	}
	transport, ok := manager.httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport type = %T, want *http.Transport", manager.httpClient.Transport)
	}
	request, _ := http.NewRequest(http.MethodGet, "https://github.com", nil)
	got, err := transport.Proxy(request)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != proxyURL.String() {
		t.Fatalf("proxy = %q, want %q", got, proxyURL)
	}
}

func TestDefaultLockPathIgnoresTMPDIR(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", t.TempDir())
	manager, err := New(Config{
		Home:     filepath.Join(t.TempDir(), "home"),
		DataHome: filepath.Join(t.TempDir(), "data"),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("/tmp", fmt.Sprintf("omyaipc-opencode-%d.lock", os.Getuid()))
	if manager.lockPath != want {
		t.Fatalf("lock path = %q, want %q", manager.lockPath, want)
	}
}
