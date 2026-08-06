package publicscan

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanClassifiesUnsafeContent(t *testing.T) {
	root := t.TempDir()
	userName := "local-" + "fixture-user"
	credential := "sk-" + "FAKECREDENTIALVALUE123456789"
	hostName := "fixture" + ".local"
	ipAddress := strings.Join([]string{"192", "168", "50", "17"}, ".")
	homePath := "/" + "home/" + userName + "/state"

	if err := os.MkdirAll(filepath.Join(root, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".omo"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := strings.Join([]string{
		"api_" + "key=" + credential,
		"username: " + userName,
		"hostname: " + hostName,
		"address: " + ipAddress,
		"state_path: " + homePath,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, "snapshot.txt"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "logs", "session.log"), []byte("raw session record\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".omo", "inventory.md"), []byte("private inventory\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	findings, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	classes := make(map[Class]bool)
	for _, finding := range findings {
		classes[finding.Class] = true
		if strings.Contains(finding.Detail, credential) {
			t.Fatalf("finding leaked credential value: %q", finding.Detail)
		}
	}
	for _, required := range []Class{ClassCredential, ClassIdentity, ClassAbsolutePath, ClassRawLog, ClassForbiddenRoot} {
		if !classes[required] {
			t.Errorf("missing finding class %q in %#v", required, findings)
		}
	}
}

func TestScanAcceptsPublicPlaceholders(t *testing.T) {
	root := t.TempDir()
	content := strings.Join([]string{
		"api_" + "key=<redacted>",
		"username: example-user",
		"hostname: example.invalid",
		"state_path: /home/<user>/state",
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	findings, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("public placeholders produced findings: %#v", findings)
	}
}

func TestScanSkipsGitDirectory(t *testing.T) {
	root := t.TempDir()
	gitDir := filepath.Join(root, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	unsafe := "api_" + "key=sk-" + "FAKECREDENTIALVALUE123456789\n"
	if err := os.WriteFile(filepath.Join(gitDir, "secret.txt"), []byte(unsafe), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("public fixture\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	findings, err := Scan(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("git directory produced findings: %#v", findings)
	}
}
