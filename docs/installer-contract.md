# OMyAIPC Linux Installer Contract

The installer is Phase 2 bootstrap work. It installs OMyAIPC itself as a bundled public Mode B workspace. It is separate from both the Phase 5 standalone management GUI and the four-command OpenCode CLI lifecycle in `cmd/omyaipc`.

## Current Capability

The current `cmd/installer` implementation is a Wails installer for the OMyAIPC workspace:

- The default destination is `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace`. The user may instead choose an existing parent directory; the installer then creates `<selected-parent>/OMyAIPC` without overwriting an existing child. The selected workspace path is shown in the preview and bound to the one-use confirmation token together with the payload fingerprint.
- The payload is bundled with the installer, comes from the public export allowlist, and is covered by a SHA-256 manifest. The resulting workspace is a clean, complete public Mode B workspace. Private files never ship.
- It creates `$HOME/.local/bin/omyaipc`, which executes `opencode <workspace>`, and an XDG desktop entry.
- It requires Linux amd64, glibc, non-root execution, and network access when a command-line prerequisite is missing.
- Existing OpenCode CLI and Go commands are reused unchanged. When either command is absent, the installer fetches the latest release from its official source, verifies the advertised size and SHA-256, and installs it only for the current user. OpenCode Desktop is neither required nor installed.
- It has no version field. Its workspace selector is exactly `bundled payload`; prerequisite versions are resolved only during execution from the official OpenCode GitHub release metadata and the official go.dev download metadata.
- It presents six preview fields, including the resolved workspace destination, and requires the user to confirm that preview. Changing the directory invalidates the old preview. It then requires a separate final modal confirmation before writing.
- The system check reports OMyAIPC as not installed, incomplete, installed with some files that differ from the current installer, or complete. Missing managed targets are incomplete; when all three targets exist but their payload, modes, launcher, or desktop entry differ from the current installer, the UI says "Installed, but some files differ from this installer" without claiming the installation is incomplete. During installation, the hardware panel changes into a live operation page: Check, Copy, Verify, and Activate update both stage rails, the current download or real payload filename, recent activity, and overall percentage. Existing OpenCode and Go are shown as reused; missing ones are shown as automatic installs. The bundled payload requires no download.
- It is first-install only. If the workspace destination or another managed target would be overwritten, installation stops.
- It does not provide workspace overwrite, upgrade, rollback, or uninstall.
- It does not invent a workspace receipt or workspace version. When it installs a missing command-line tool, the verified upstream version and digest are retained as execution evidence; they do not become a workspace release claim or structured receipt.

## Safety Boundary

The executable installer preserves this workspace boundary:

1. Show exact action, selector, managed targets, changes, rollback implications, and preconditions.
2. Use `bundled payload` as the selector and show no version field.
3. Name the workspace destination, launcher, and XDG desktop entry as managed targets.
4. State that the change is a first install and that there is no current workspace overwrite, upgrade, rollback, or uninstall path.
5. Require explicit preview confirmation and a final modal confirmation.
6. Verify the bundled public payload against its SHA-256 manifest and keep private files outside the payload.

The native directory chooser selects a parent directory, not the final workspace itself. Custom installs stage on the selected parent filesystem before verification and no-replace activation, so choosing another mounted disk does not weaken the atomic workspace activation boundary.

The installer is not a daemon, does not perform unattended installation, and does not weaken the Linux-only policy. It never replaces an existing OpenCode or Go command. Automatic prerequisite installation is allowed only when the corresponding command and activation targets are absent.

The three managed targets cannot be committed as one cross-directory atomic operation. The installer never deletes by pathname during failure recovery and never overwrites an existing target. If interruption or a concurrent same-user write leaves a newly committed residual, that residual stays visible and blocks retry until the user explicitly chooses how to handle it.

## Phase Boundary

Phase 2 installer work ends at first installation of the bundled Mode B workspace plus one-time bootstrap of missing OpenCode CLI and Go prerequisites. Workspace overwrite, upgrade, rollback, and uninstall are not current capabilities. The four separate `cmd/omyaipc` commands continue to manage later OpenCode CLI lifecycle operations and do not fill the workspace lifecycle gaps. A persistent client that displays plans, receipts, verify results, rollback history, and multi-member lifecycle state remains Phase 5 and must use the future shared Go engine.
