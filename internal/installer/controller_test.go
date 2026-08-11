package installer

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeLifecycle struct {
	blocker        error
	fingerprint    string
	calls          int
	result         InstallResult
	err            error
	inspected      string
	installed      string
	inspection     Inspection
	openCodeAction string
	goAction       string
}

func (fake *fakeLifecycle) InspectInstall(workspace string) (Inspection, error) {
	fake.inspected = workspace
	fingerprint := fake.fingerprint
	if fingerprint == "" {
		fingerprint = "fixture-fingerprint"
	}
	openCodeAction := fake.openCodeAction
	if openCodeAction == "" {
		openCodeAction = OpenCodeReuse
	}
	goAction := fake.goAction
	if goAction == "" {
		goAction = GoReuse
	}
	return Inspection{Fingerprint: fingerprint, OpenCodeAction: openCodeAction, OpenCodePath: "/example/opencode", GoAction: goAction, GoPath: "/example/go"}, fake.blocker
}

func (fake *fakeLifecycle) Install(_ context.Context, inspection Inspection, workspace string) (InstallResult, error) {
	fake.calls++
	fake.installed = workspace
	fake.inspection = inspection
	if inspection.Fingerprint == "" {
		return InstallResult{}, errors.New("missing fingerprint")
	}
	return fake.result, fake.err
}

func TestPrepareInstallPlansOpenCodeWhenMissing(t *testing.T) {
	lifecycle := &fakeLifecycle{openCodeAction: OpenCodeInstall}
	controller := NewController(lifecycle, bytes.NewReader(bytes.Repeat([]byte{0x43}, 32)))
	preview, err := controller.PrepareInstall("/example/OMyAIPC")
	if err != nil {
		t.Fatal(err)
	}
	if preview.Selector != "bundled payload" || !containsText(preview.Changes, "latest OpenCode CLI release") {
		t.Fatalf("OpenCode install preview = %#v", preview)
	}
	if preview.ManagedTargets[0] != "/example/OMyAIPC" {
		t.Fatalf("primary confirmation target = %q", preview.ManagedTargets[0])
	}
}

func TestPrepareInstallPlansGoWhenMissing(t *testing.T) {
	lifecycle := &fakeLifecycle{goAction: GoInstall}
	controller := NewController(lifecycle, bytes.NewReader(bytes.Repeat([]byte{0x44}, 32)))
	preview, err := controller.PrepareInstall("/example/OMyAIPC")
	if err != nil {
		t.Fatal(err)
	}
	if preview.Selector != "bundled payload" || !containsText(preview.Changes, "latest stable Go toolchain") {
		t.Fatalf("Go install preview = %#v", preview)
	}
	if !containsValue(preview.ManagedTargets, "$HOME/.local/bin/go") {
		t.Fatalf("Go activation target is missing: %#v", preview.ManagedTargets)
	}
}

func TestPrepareInstallDescribesBundledWorkspace(t *testing.T) {
	lifecycle := &fakeLifecycle{}
	controller := NewController(lifecycle, bytes.NewReader(bytes.Repeat([]byte{0x42}, 32)))

	workspace := "/example/OMyAIPC"
	preview, err := controller.PrepareInstall(workspace)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Selector != "bundled payload" {
		t.Fatalf("selector = %q", preview.Selector)
	}
	if preview.ExactCommand != "Install the bundled OMyAIPC public workspace" {
		t.Fatalf("action = %q", preview.ExactCommand)
	}
	if !containsValue(preview.ManagedTargets, workspace) {
		t.Fatalf("preview omitted workspace target: %#v", preview.ManagedTargets)
	}
	if !containsText(preview.Changes, "omyaipc launcher") {
		t.Fatalf("preview omitted launcher change: %#v", preview.Changes)
	}
	if preview.ConfirmationToken == "" || !preview.CanConfirm {
		t.Fatal("safe preview did not issue a confirmation token")
	}
	if lifecycle.calls != 0 {
		t.Fatal("preparing a preview executed the lifecycle")
	}
	if lifecycle.inspected != workspace {
		t.Fatalf("inspected workspace = %q, want %q", lifecycle.inspected, workspace)
	}
}

func TestPrepareInstallSurfacesSafetyBlockerWithoutToken(t *testing.T) {
	controller := NewController(&fakeLifecycle{blocker: errors.New("safety blocked: OMyAIPC workspace already exists")}, bytes.NewReader(bytes.Repeat([]byte{0x24}, 32)))

	preview, err := controller.PrepareInstall("/example/OMyAIPC")
	if err != nil {
		t.Fatal(err)
	}
	if preview.CanConfirm || preview.ConfirmationToken != "" {
		t.Fatal("blocked preview issued a confirmation token")
	}
	if !strings.Contains(preview.Blocked, "already exists") || !strings.Contains(preview.Blocked, "Recovery:") {
		t.Fatalf("blocker = %q", preview.Blocked)
	}
}

func TestConfirmInstallConsumesTokenOnce(t *testing.T) {
	evidence := "installed OMyAIPC workspace at /example/workspace"
	lifecycle := &fakeLifecycle{result: InstallResult{Workspace: "/example/workspace", Evidence: evidence}}
	controller := NewController(lifecycle, bytes.NewReader(bytes.Repeat([]byte{0x42}, 32)))
	workspace := "/example/OMyAIPC"
	preview, err := controller.PrepareInstall(workspace)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := controller.ConfirmInstall(context.Background(), "wrong-token"); err == nil {
		t.Fatal("wrong token unexpectedly passed")
	}
	result, err := controller.ConfirmInstall(context.Background(), preview.ConfirmationToken)
	if err != nil {
		t.Fatalf("confirm install: %v", err)
	}
	if result.Evidence != evidence || lifecycle.calls != 1 || lifecycle.installed != workspace {
		t.Fatalf("result = %#v, calls = %d", result, lifecycle.calls)
	}
	if _, err := controller.ConfirmInstall(context.Background(), preview.ConfirmationToken); err == nil {
		t.Fatal("reused token unexpectedly passed")
	}
}

func TestNewPreviewInvalidatesPreviousToken(t *testing.T) {
	tokens := append(bytes.Repeat([]byte{0x11}, 32), bytes.Repeat([]byte{0x22}, 32)...)
	lifecycle := &fakeLifecycle{}
	controller := NewController(lifecycle, bytes.NewReader(tokens))
	first, err := controller.PrepareInstall("/example/first/OMyAIPC")
	if err != nil {
		t.Fatal(err)
	}
	secondWorkspace := "/example/second/OMyAIPC"
	second, err := controller.PrepareInstall(secondWorkspace)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.ConfirmInstall(context.Background(), first.ConfirmationToken); err == nil {
		t.Fatal("superseded token unexpectedly passed")
	}
	if _, err := controller.ConfirmInstall(context.Background(), second.ConfirmationToken); err != nil {
		t.Fatalf("latest token failed: %v", err)
	}
	if lifecycle.installed != secondWorkspace {
		t.Fatalf("installed workspace = %q, want %q", lifecycle.installed, secondWorkspace)
	}
}

func TestCancelInstallInvalidatesMatchingToken(t *testing.T) {
	controller := NewController(&fakeLifecycle{}, bytes.NewReader(bytes.Repeat([]byte{0x42}, 32)))
	preview, err := controller.PrepareInstall("/example/OMyAIPC")
	if err != nil {
		t.Fatal(err)
	}
	controller.CancelInstall(preview.ConfirmationToken)
	if _, err := controller.ConfirmInstall(context.Background(), preview.ConfirmationToken); err == nil {
		t.Fatal("cancelled token unexpectedly passed")
	}
}

func TestChangingDirectoryInvalidatesPendingPreview(t *testing.T) {
	controller := NewController(&fakeLifecycle{}, bytes.NewReader(bytes.Repeat([]byte{0x51}, 32)))
	preview, err := controller.PrepareInstall("/example/first/OMyAIPC")
	if err != nil {
		t.Fatal(err)
	}
	if err := controller.InvalidatePreview(); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.ConfirmInstall(context.Background(), preview.ConfirmationToken); err == nil {
		t.Fatal("directory change left the previous token valid")
	}
}

func containsValue(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsText(values []string, want string) bool {
	for _, value := range values {
		if strings.Contains(value, want) {
			return true
		}
	}
	return false
}
