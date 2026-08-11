package installer

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type DoctorReport struct {
	Status   string `json:"status"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	OpenCode string `json:"opencode"`
	Go       struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	} `json:"go"`
	Network struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"network"`
	Support struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"support"`
	System struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Kernel  string `json:"kernel"`
	} `json:"system"`
	GPUs []GPU `json:"gpus"`
}

type GPU struct {
	Vendor     string `json:"vendor"`
	Name       string `json:"name"`
	MemoryMiB  string `json:"memory_mib"`
	MemoryType string `json:"memory_type"`
}

type RowState string

const (
	StateInstalled RowState = "installed"
	StateMissing   RowState = "missing"
	StateWarning   RowState = "warning"
	StateDifferent RowState = "different"
	StateInfo      RowState = "info"
)

type Row struct {
	ID     string   `json:"id"`
	Label  string   `json:"label"`
	Detail string   `json:"detail"`
	State  RowState `json:"state"`
}

type Snapshot struct {
	Status   string `json:"status"`
	ReadOnly bool   `json:"readOnly"`
	Rows     []Row  `json:"rows"`
}

func DecodeDoctor(reader io.Reader) (DoctorReport, error) {
	var report DoctorReport
	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&report); err != nil {
		return DoctorReport{}, fmt.Errorf("decode Doctor report: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return DoctorReport{}, fmt.Errorf("decode Doctor report: trailing JSON value")
		}
		return DoctorReport{}, fmt.Errorf("decode Doctor report: trailing data: %w", err)
	}
	if err := validateDoctor(report); err != nil {
		return DoctorReport{}, err
	}
	return report, nil
}

func BuildSnapshot(report DoctorReport) Snapshot {
	rows := []Row{
		{
			ID:     "system",
			Label:  "System",
			Detail: systemDetail(report.System.Name, report.System.Version),
			State:  stateForValue(report.System.Name),
		},
		{
			ID:     "kernel",
			Label:  "Kernel",
			Detail: report.System.Kernel,
			State:  stateForValue(report.System.Kernel),
		},
	}

	if len(report.GPUs) == 0 {
		rows = append(rows, Row{ID: "graphics", Label: "Graphics", Detail: "CPU only", State: StateInfo})
	} else {
		for index, gpu := range report.GPUs {
			detail := strings.ToUpper(gpu.Vendor) + " - " + gpu.Name
			rows = append(rows, Row{
				ID:     fmt.Sprintf("gpu-%d", index),
				Label:  "Graphics",
				Detail: detail,
				State:  StateInstalled,
			})
		}
	}

	networkState := StateWarning
	if report.Network.Status == "online" {
		networkState = StateInstalled
	}
	rows = append(rows,
		Row{
			ID:     "go",
			Label:  "Go",
			Detail: fallback(report.Go.Version, "Go toolchain"),
			State:  presentState(report.Go.Status),
		},
		Row{
			ID:     "network",
			Label:  "GitHub connection",
			Detail: fmt.Sprintf("GitHub (%s)", fallback(report.Network.Reason, report.Network.Status)),
			State:  networkState,
		},
		Row{
			ID:     "opencode",
			Label:  "OpenCode",
			Detail: "OpenCode CLI",
			State:  presentState(report.OpenCode),
		},
	)

	return Snapshot{Status: report.Status, ReadOnly: true, Rows: rows}
}

func validateDoctor(report DoctorReport) error {
	if report.Status != "ok" && report.Status != "warning" {
		return fmt.Errorf("decode Doctor report: invalid status %q", report.Status)
	}
	if report.OS != "Linux" || report.Support.Status != "supported" {
		return fmt.Errorf("decode Doctor report: unsupported platform")
	}
	if report.Arch == "" || report.OpenCode == "" || report.Network.Status == "" || report.Network.Reason == "" {
		return fmt.Errorf("decode Doctor report: missing required platform fields")
	}
	if report.OpenCode != "present" && report.OpenCode != "absent" {
		return fmt.Errorf("decode Doctor report: invalid OpenCode status %q", report.OpenCode)
	}
	if report.Network.Status != "online" && report.Network.Status != "unavailable" {
		return fmt.Errorf("decode Doctor report: invalid network status %q", report.Network.Status)
	}
	if report.System.Name == "" || report.System.Version == "" || report.System.Kernel == "" || report.GPUs == nil {
		return fmt.Errorf("decode Doctor report: missing required system fields")
	}
	for _, gpu := range report.GPUs {
		if (gpu.Vendor != "nvidia" && gpu.Vendor != "amd" && gpu.Vendor != "intel") || gpu.Name == "" || gpu.MemoryMiB == "" || gpu.MemoryType == "" {
			return fmt.Errorf("decode Doctor report: invalid GPU entry")
		}
	}
	return nil
}

func systemDetail(name, version string) string {
	if version == "unavailable" || strings.Contains(strings.ToLower(name), strings.ToLower(version)) {
		return name
	}
	return strings.TrimSpace(name + " " + version)
}

func stateForValue(value string) RowState {
	if value == "" || value == "unknown" || value == "unavailable" {
		return StateWarning
	}
	return StateInstalled
}

func presentState(value string) RowState {
	if value == "present" {
		return StateInstalled
	}
	return StateMissing
}

func fallback(values ...string) string {
	for _, value := range values {
		if value != "" && value != "unavailable" {
			return value
		}
	}
	return "unknown"
}
