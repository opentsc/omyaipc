package installer

import (
	"strings"
	"testing"
)

func TestBuildSnapshotUsesDetectedNVIDIA(t *testing.T) {
	report := decodeFixture(t, `{
		"status":"ok",
		"os":"Linux",
		"arch":"x86_64",
		"opencode":"absent",
		"go":{"status":"present","version":"go version go1.24.5 linux/amd64"},
		"network":{"status":"online","reason":"reachable"},
		"support":{"status":"supported","reason":"linux-only"},
		"system":{"name":"Fixture Linux","version":"42","kernel":"fixture-kernel"},
		"gpus":[{"vendor":"nvidia","name":"Fixture NVIDIA GPU","memory_mib":"8192","memory_type":"dedicated"}]
	}`)

	snapshot := BuildSnapshot(report)

	assertRow(t, snapshot, "system", "Fixture Linux 42", StateInstalled)
	assertRow(t, snapshot, "kernel", "fixture-kernel", StateInstalled)
	assertRow(t, snapshot, "gpu-0", "NVIDIA - Fixture NVIDIA GPU", StateInstalled)
	assertRow(t, snapshot, "opencode", "OpenCode CLI", StateMissing)
	assertRow(t, snapshot, "go", "go version go1.24.5 linux/amd64", StateInstalled)
	if !snapshot.ReadOnly {
		t.Fatal("installer skeleton must remain read-only")
	}
}

func TestBuildSnapshotUsesDetectedAMDAndIntel(t *testing.T) {
	report := decodeFixture(t, `{
		"status":"warning",
		"os":"Linux",
		"arch":"x86_64",
		"opencode":"present",
		"network":{"status":"unavailable","reason":"offline"},
		"support":{"status":"supported","reason":"linux-only"},
		"system":{"name":"Fixture Linux","version":"42","kernel":"fixture-kernel"},
		"gpus":[
			{"vendor":"amd","name":"Fixture AMD GPU","memory_mib":"4096","memory_type":"dedicated"},
			{"vendor":"intel","name":"Fixture Intel GPU","memory_mib":"unavailable","memory_type":"shared"}
		]
	}`)

	snapshot := BuildSnapshot(report)

	assertRow(t, snapshot, "gpu-0", "AMD - Fixture AMD GPU", StateInstalled)
	assertRow(t, snapshot, "gpu-1", "INTEL - Fixture Intel GPU", StateInstalled)
	assertRow(t, snapshot, "network", "GitHub (offline)", StateWarning)
	assertRow(t, snapshot, "opencode", "OpenCode CLI", StateInstalled)
}

func TestBuildSnapshotReportsCPUOnly(t *testing.T) {
	report := decodeFixture(t, `{
		"status":"ok",
		"os":"Linux",
		"arch":"x86_64",
		"opencode":"present",
		"network":{"status":"online","reason":"reachable"},
		"support":{"status":"supported","reason":"linux-only"},
		"system":{"name":"Fixture Linux","version":"42","kernel":"fixture-kernel"},
		"gpus":[]
	}`)

	snapshot := BuildSnapshot(report)

	assertRow(t, snapshot, "graphics", "CPU only", StateInfo)
}

func TestDecodeDoctorRejectsMalformedJSON(t *testing.T) {
	if _, err := DecodeDoctor(strings.NewReader(`{"status":`)); err == nil {
		t.Fatal("expected malformed Doctor JSON to fail")
	}
}

func TestDecodeDoctorRejectsUnsupportedAndIncompleteReports(t *testing.T) {
	unsupported := `{"status":"warning","os":"Darwin","arch":"arm64","opencode":"absent","network":{"status":"unavailable","reason":"offline"},"support":{"status":"unsupported","reason":"linux-only"},"system":{"name":"unavailable","version":"unavailable","kernel":"unavailable"},"gpus":[]}`
	if _, err := DecodeDoctor(strings.NewReader(unsupported)); err == nil {
		t.Fatal("expected unsupported Doctor report to fail")
	}
	if _, err := DecodeDoctor(strings.NewReader(`{"status":"ok"}`)); err == nil {
		t.Fatal("expected incomplete Doctor report to fail")
	}
}

func TestDecodeDoctorRejectsTrailingJSON(t *testing.T) {
	input := `{"status":"ok","os":"Linux","arch":"x86_64","opencode":"present","network":{"status":"online","reason":"reachable"},"support":{"status":"supported","reason":"linux-only"},"system":{"name":"Fixture Linux","version":"42","kernel":"fixture-kernel"},"gpus":[]} {}`
	if _, err := DecodeDoctor(strings.NewReader(input)); err == nil {
		t.Fatal("expected trailing JSON to fail")
	}
}

func TestBuildSnapshotDoesNotRepeatSystemVersion(t *testing.T) {
	report := decodeFixture(t, `{
		"status":"ok",
		"os":"Linux",
		"arch":"x86_64",
		"opencode":"present",
		"network":{"status":"online","reason":"reachable"},
		"support":{"status":"supported","reason":"linux-only"},
		"system":{"name":"Fixture Linux 42","version":"42","kernel":"fixture-kernel"},
		"gpus":[]
	}`)

	assertRow(t, BuildSnapshot(report), "system", "Fixture Linux 42", StateInstalled)
}

func decodeFixture(t *testing.T, input string) DoctorReport {
	t.Helper()
	report, err := DecodeDoctor(strings.NewReader(input))
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return report
}

func assertRow(t *testing.T, snapshot Snapshot, id, detail string, state RowState) {
	t.Helper()
	for _, row := range snapshot.Rows {
		if row.ID != id {
			continue
		}
		if row.Detail != detail {
			t.Fatalf("row %q detail = %q, want %q", id, row.Detail, detail)
		}
		if row.State != state {
			t.Fatalf("row %q state = %q, want %q", id, row.State, state)
		}
		return
	}
	t.Fatalf("row %q was not found", id)
}
