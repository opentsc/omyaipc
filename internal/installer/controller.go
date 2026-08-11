package installer

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/opentsc/omyaipc/internal/workspace"
)

type Lifecycle interface {
	InspectInstall(string) (Inspection, error)
	Install(context.Context, Inspection, string) (InstallResult, error)
}

const (
	OpenCodeReuse   = "reuse"
	OpenCodeInstall = "install"
	GoReuse         = "reuse"
	GoInstall       = "install"
)

type Inspection struct {
	Fingerprint    string
	OpenCodeAction string
	OpenCodePath   string
	GoAction       string
	GoPath         string
}

type InstallResult struct {
	Workspace         string `json:"workspace"`
	Evidence          string `json:"evidence"`
	InstalledOpenCode bool   `json:"installedOpenCode"`
	OpenCodeVersion   string `json:"openCodeVersion"`
	InstalledGo       bool   `json:"installedGo"`
	GoVersion         string `json:"goVersion"`
}

type Preview struct {
	ExactCommand      string   `json:"exactCommand"`
	Selector          string   `json:"selector"`
	ManagedTargets    []string `json:"managedTargets"`
	Changes           []string `json:"changes"`
	Rollback          string   `json:"rollback"`
	Preconditions     []string `json:"preconditions"`
	Blocked           string   `json:"blocked"`
	CanConfirm        bool     `json:"canConfirm"`
	ConfirmationToken string   `json:"confirmationToken"`
}

type Controller struct {
	mu         sync.Mutex
	lifecycle  Lifecycle
	random     io.Reader
	pending    string
	inspection Inspection
	workspace  string
	installing bool
}

func NewController(lifecycle Lifecycle, random io.Reader) *Controller {
	if random == nil {
		random = rand.Reader
	}
	return &Controller{lifecycle: lifecycle, random: random}
}

func (controller *Controller) PrepareInstall(workspace string) (Preview, error) {
	if workspace == "" {
		return Preview{}, fmt.Errorf("installation target is empty")
	}
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.installing {
		return Preview{}, fmt.Errorf("installation is already running")
	}
	controller.pending = ""
	controller.inspection = Inspection{}
	controller.workspace = ""

	inspection, err := controller.lifecycle.InspectInstall(workspace)
	preview := installPreview(workspace, inspection)
	if err != nil {
		preview.Blocked = blockerWithRecovery(err)
		return preview, nil
	}
	tokenBytes := make([]byte, 32)
	if _, err := io.ReadFull(controller.random, tokenBytes); err != nil {
		return Preview{}, fmt.Errorf("create confirmation token: %w", err)
	}
	preview.ConfirmationToken = hex.EncodeToString(tokenBytes)
	preview.CanConfirm = true
	controller.pending = preview.ConfirmationToken
	controller.inspection = inspection
	controller.workspace = workspace
	return preview, nil
}

func (controller *Controller) ConfirmInstall(ctx context.Context, token string) (InstallResult, error) {
	controller.mu.Lock()
	if controller.pending == "" || len(token) != len(controller.pending) || subtle.ConstantTimeCompare([]byte(token), []byte(controller.pending)) != 1 {
		controller.mu.Unlock()
		return InstallResult{}, fmt.Errorf("confirmation token is invalid or expired")
	}
	controller.pending = ""
	inspection := controller.inspection
	workspace := controller.workspace
	controller.inspection = Inspection{}
	controller.workspace = ""
	controller.installing = true
	controller.mu.Unlock()

	defer func() {
		controller.mu.Lock()
		controller.installing = false
		controller.mu.Unlock()
	}()
	return controller.lifecycle.Install(ctx, inspection, workspace)
}

func (controller *Controller) CancelInstall(token string) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.pending != "" && len(token) == len(controller.pending) && subtle.ConstantTimeCompare([]byte(token), []byte(controller.pending)) == 1 {
		controller.pending = ""
		controller.inspection = Inspection{}
		controller.workspace = ""
	}
}

func (controller *Controller) InvalidatePreview() error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.installing {
		return fmt.Errorf("installation is already running")
	}
	controller.pending = ""
	controller.inspection = Inspection{}
	controller.workspace = ""
	return nil
}

func installPreview(workspace string, inspection Inspection) Preview {
	preview := Preview{
		ExactCommand: "Install the bundled OMyAIPC public workspace",
		Selector:     "bundled payload",
		ManagedTargets: []string{
			workspace,
			"$HOME/.local/bin/omyaipc",
			"${XDG_DATA_HOME:-$HOME/.local/share}/applications/org.opentsc.OMyAIPC.desktop",
			"${XDG_RUNTIME_DIR:-/tmp}/omyaipc-workspace-<uid>.lock",
		},
		Changes: []string{
			"verify every file in the bundled public OMyAIPC payload against its SHA-256 manifest",
			"create an OMyAIPC folder in the selected installation directory and copy the clean Mode B workspace into it",
			"create the omyaipc launcher that opens the installed workspace in OpenCode",
			"create the OMyAIPC application-menu entry",
		},
		Rollback: "The installer never replaces an existing target. If activation is interrupted after a target is committed, the new residual remains visible and blocks retry until the user chooses how to remove it.",
		Preconditions: []string{
			"Linux amd64 with glibc",
			"non-root user",
			"the bundled public payload and SHA-256 manifest are valid",
			"the selected parent directory exists as a writable real directory",
			"the OMyAIPC workspace, launcher, and desktop entry do not already exist",
		},
	}
	installedPrerequisite := false
	if inspection.GoAction == GoInstall {
		installedPrerequisite = true
		preview.ManagedTargets = append(preview.ManagedTargets,
			"${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/go/current",
			"$HOME/.local/bin/go",
			"$HOME/.local/bin/gofmt",
			"${XDG_RUNTIME_DIR:-/tmp}/omyaipc-go-<uid>.lock",
		)
		preview.Changes = append([]string{
			"resolve the latest stable Go toolchain at execution time from go.dev",
			"verify the official Go archive size and SHA-256 checksum before activating it for this user",
		}, preview.Changes...)
		preview.Preconditions = append(preview.Preconditions,
			"go.dev is reachable for the Go toolchain download",
			"no Go command, activation link, or residual managed Go toolchain exists",
		)
	} else {
		preview.Preconditions = append(preview.Preconditions, "the existing Go command remains available and unchanged")
	}
	if inspection.OpenCodeAction == OpenCodeInstall {
		installedPrerequisite = true
		preview.ManagedTargets = append(preview.ManagedTargets,
			"${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode/current/opencode",
			"$HOME/.local/bin/opencode",
			"${XDG_RUNTIME_DIR:-/tmp}/omyaipc-opencode-<uid>.lock",
		)
		preview.Changes = append([]string{
			"resolve the latest OpenCode CLI release at execution time from the approved GitHub release source",
			"verify the OpenCode archive size and SHA-256 digest, extract one executable, and run --version in isolation",
			"activate the verified OpenCode CLI without replacing any existing OpenCode command",
		}, preview.Changes...)
		preview.Preconditions = append(preview.Preconditions,
			"GitHub is reachable for the OpenCode release download",
			"OpenCode Desktop is absent and no OpenCode process is active",
			"no foreign OpenCode activation or residual managed OpenCode state exists",
		)
	} else {
		preview.Preconditions = append(preview.Preconditions, "the existing OpenCode CLI remains available and unchanged")
	}
	if installedPrerequisite {
		preview.ExactCommand = "Install missing command-line tools and the bundled OMyAIPC public workspace"
		preview.Rollback = "The installer never replaces an existing target. If a verified command-line tool finishes installing but the workspace later fails, that tool remains available for a safe retry; the installer does not delete it automatically."
	}
	return preview
}
func blockerWithRecovery(err error) string {
	message := err.Error()
	recovery := "Resolve the reported precondition, then create a new preview."
	switch {
	case strings.Contains(message, "another OMyAIPC install"):
		recovery = "Wait for the other OMyAIPC installation to finish, then create a new preview."
	case strings.Contains(message, "OpenCode CLI is required"):
		recovery = "Install OpenCode or make its command available, then create a new preview."
	case strings.Contains(message, "Go is required"):
		recovery = "Install the required Go toolchain, then create a new preview."
	case strings.Contains(message, "already exists"):
		recovery = "Keep the existing OMyAIPC installation, or remove it yourself before creating a new preview. The installer will not overwrite it."
	}
	return message + " Recovery: " + recovery
}

type WorkspaceLifecycle struct {
	manager *workspace.Manager
}

func NewWorkspaceLifecycle(manager *workspace.Manager) *WorkspaceLifecycle {
	return &WorkspaceLifecycle{manager: manager}
}

func (lifecycle *WorkspaceLifecycle) InspectInstall(workspacePath string) (Inspection, error) {
	manager, err := lifecycle.manager.WithWorkspace(workspacePath)
	if err != nil {
		return Inspection{}, err
	}
	fingerprint, err := manager.InspectInstall()
	return Inspection{Fingerprint: fingerprint, OpenCodeAction: OpenCodeReuse}, err
}

func (lifecycle *WorkspaceLifecycle) Install(ctx context.Context, inspection Inspection, workspacePath string) (InstallResult, error) {
	manager, err := lifecycle.manager.WithWorkspace(workspacePath)
	if err != nil {
		return InstallResult{}, err
	}
	result, err := manager.Install(ctx, inspection.Fingerprint)
	if err != nil {
		return InstallResult{}, err
	}
	return InstallResult{
		Workspace: result.Workspace,
		Evidence:  fmt.Sprintf("installed OMyAIPC workspace at %s", result.Workspace),
	}, nil
}
