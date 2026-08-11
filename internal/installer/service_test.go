package installer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestServiceAcceptsDoctorJSONFromWarningExit(t *testing.T) {
	script := writeDoctorFixture(t, `#!/bin/sh
printf '%s\n' '{"status":"warning","os":"Linux","arch":"x86_64","opencode":"absent","network":{"status":"unavailable","reason":"offline"},"support":{"status":"supported","reason":"linux-only"},"system":{"name":"Fixture Linux","version":"42","kernel":"fixture-kernel"},"gpus":[]}'
exit 1
`)

	snapshot, err := NewService(script).Check(context.Background())
	if err != nil {
		t.Fatalf("check warning report: %v", err)
	}
	if snapshot.Status != "warning" {
		t.Fatalf("status = %q, want warning", snapshot.Status)
	}
}

func TestServiceReportsDoctorFailureWithoutJSON(t *testing.T) {
	script := writeDoctorFixture(t, `#!/bin/sh
printf 'fixture failure\n' >&2
exit 1
`)

	if _, err := NewService(script).Check(context.Background()); err == nil {
		t.Fatal("expected Doctor failure")
	}
}

func TestServicePassesAdditionalEnvironmentToDoctor(t *testing.T) {
	script := writeDoctorFixture(t, `#!/bin/sh
test "$HTTPS_PROXY" = 'http://proxy.example:8443' || exit 2
printf '%s\n' '{"status":"ok","os":"Linux","arch":"x86_64","opencode":"absent","network":{"status":"online","reason":"reachable"},"support":{"status":"supported","reason":"linux-only"},"system":{"name":"Fixture Linux","version":"42","kernel":"fixture-kernel"},"gpus":[]}'
`)

	snapshot, err := NewService(script, "HTTPS_PROXY=http://proxy.example:8443").Check(context.Background())
	if err != nil {
		t.Fatalf("check with additional environment: %v", err)
	}
	if snapshot.Status != "ok" {
		t.Fatalf("status = %q, want ok", snapshot.Status)
	}
}

func writeDoctorFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "doctor.sh")
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatalf("write Doctor fixture: %v", err)
	}
	return path
}
