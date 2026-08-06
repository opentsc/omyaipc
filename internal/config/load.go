package config

import (
	"fmt"

	"github.com/opentsc/omyaipc/internal/schema"
)

func ParseManifest(data []byte) (Manifest, error) {
	var manifest Manifest
	if err := schema.Decode(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("parse desired manifest: %w", err)
	}
	for index := range manifest.Members {
		if manifest.Members[index].State == "" {
			if manifest.Members[index].DesiredState != "" {
				manifest.Members[index].State = manifest.Members[index].DesiredState
			} else {
				manifest.Members[index].State = manifest.Members[index].Desired
			}
		}
	}
	if err := manifest.validate(); err != nil {
		return Manifest{}, fmt.Errorf("validate desired manifest: %w", err)
	}
	return manifest, nil
}

func LoadManifest(path string) (Manifest, error) {
	data, err := schema.ReadSource(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("load desired manifest: %w", err)
	}
	return ParseManifest(data)
}

func ParseObserved(data []byte) (ObservedReport, error) {
	var report ObservedReport
	if err := schema.Decode(data, &report); err != nil {
		return ObservedReport{}, fmt.Errorf("parse observed report: %w", err)
	}
	if err := report.validate(); err != nil {
		return ObservedReport{}, fmt.Errorf("validate observed report: %w", err)
	}
	return report, nil
}

func LoadObserved(path string) (ObservedReport, error) {
	data, err := schema.ReadSource(path)
	if err != nil {
		return ObservedReport{}, fmt.Errorf("load observed report: %w", err)
	}
	return ParseObserved(data)
}

func ParsePlan(data []byte) (CanonicalPlan, error) {
	var plan CanonicalPlan
	if err := schema.Decode(data, &plan); err != nil {
		return CanonicalPlan{}, fmt.Errorf("parse canonical plan: %w", err)
	}
	if err := plan.validate(); err != nil {
		return CanonicalPlan{}, fmt.Errorf("validate canonical plan: %w", err)
	}
	return plan, nil
}

func ParseCanonicalPlan(data []byte) (CanonicalPlan, error) {
	return ParsePlan(data)
}

func LoadPlan(path string) (CanonicalPlan, error) {
	data, err := schema.ReadSource(path)
	if err != nil {
		return CanonicalPlan{}, fmt.Errorf("load canonical plan: %w", err)
	}
	return ParsePlan(data)
}

func ParseInstallReceipt(data []byte) (InstallReceipt, error) {
	var receipt InstallReceipt
	if err := schema.Decode(data, &receipt); err != nil {
		return InstallReceipt{}, fmt.Errorf("parse install receipt: %w", err)
	}
	if err := receipt.validate(); err != nil {
		return InstallReceipt{}, fmt.Errorf("validate install receipt: %w", err)
	}
	return receipt, nil
}

func ParseReceipt(data []byte) (InstallReceipt, error) {
	return ParseInstallReceipt(data)
}

func LoadInstallReceipt(path string) (InstallReceipt, error) {
	data, err := schema.ReadSource(path)
	if err != nil {
		return InstallReceipt{}, fmt.Errorf("load install receipt: %w", err)
	}
	return ParseInstallReceipt(data)
}

func ParseInstallLock(data []byte) (InstallLock, error) {
	var lock InstallLock
	if err := schema.Decode(data, &lock); err != nil {
		return InstallLock{}, fmt.Errorf("parse install lock: %w", err)
	}
	if err := lock.validate(); err != nil {
		return InstallLock{}, fmt.Errorf("validate install lock: %w", err)
	}
	return lock, nil
}

func ParseLock(data []byte) (InstallLock, error) {
	return ParseInstallLock(data)
}

func LoadInstallLock(path string) (InstallLock, error) {
	data, err := schema.ReadSource(path)
	if err != nil {
		return InstallLock{}, fmt.Errorf("load install lock: %w", err)
	}
	return ParseInstallLock(data)
}
