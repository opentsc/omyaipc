# OMyAIPC Roadmap

This roadmap is the long-term plan for the canonical Linux workspace. It is decision complete: each phase defines entry criteria, deliverables, exit criteria, and dependencies. Only the current baseline is implemented now. Every later phase is roadmap work until its exit criteria pass.

## Permanent Scope Lock

OMyAIPC is Linux only forever. It will not support macOS or Windows. It will not add cross-platform CI. This is a product boundary, not a temporary omission. All future clients, installers, tests, and release artifacts target Linux only.

The root workspace remains canonical. Public core and private local management stay separate. OpenCode is the first prerequisite and bootstrap workspace manager. After bootstrap, Codex and Claude Code are supported workspace managers. A standalone Linux GUI and an embedded Agent are future clients of one shared Go engine, not current capabilities.

The configurable model recommendation is GPT-5.6 Terra Fast or Kimi K3 as the preferred management model, with GLM-5.2 as fallback. The first bootstrap may use a free model currently available through OpenCode. Availability and cost are controlled by third parties. The project never promises bundled access, free permanence, quota, or compatibility.

## Current Baseline

The current version implements the public core, the project-as-skill natural-language surface, Doctor facts with the read-only `--recommend` surface, a bundled Mode B workspace installer, and an independent narrow OpenCode CLI binary lifecycle:

- **Project-as-skill natural-language surface**. OpenCode loads `.opencode/skills/omyaipc-maintenance/SKILL.md` directly as the canonical playbook; Claude Code reaches the same skill through `CLAUDE.md` (which imports `AGENTS.md`) plus `.claude/skills/omyaipc-maintenance/SKILL.md`; Codex reaches it through `AGENTS.md` plus `.agents/skills/omyaipc-maintenance/SKILL.md`. The three frontmatter blocks match verbatim; the two adapter bodies only point at the canonical path and never duplicate content. Natural-language matching is model-mediated; explicit `/omyaipc-maintenance` or named skill selection is the deterministic fallback where the host supports it. `internal/skillcheck` runs the structural assertions that keep this contract honest. The skill recognises three workspace states (private canonical, public clone, incomplete/mixed); mixed workspaces stop the skill and ask the user to confirm the mode.
- **Scripts, clients, and skill deterministic layer**. `scripts/doctor.sh`, `scripts/omyaipc-verify-kb.sh`, `scripts/qa-public-safety.sh`, `scripts/scan-all-commit-trees.sh`, and `scripts/export-public.sh` are the public shell surface. `cmd/installer` installs the bundled public Mode B workspace; `cmd/omyaipc` independently manages the OpenCode CLI lifecycle. They do not share lifecycle semantics. There is no current OMyAIPC MCP server, daemon, scheduled upgrade, or Agent process.
- Read-only `scripts/doctor.sh` with text, JSON, and `--recommend` output for Linux system, resource, GPU, command visibility, Git, Go, network, proxy presence, collection status, deterministic assessment, and recommendations.
- Four independent subcommands of the OpenCode CLI binary manager — listed separately and never compressed into a single composite verb:
  - `go run ./cmd/omyaipc install [--version x.y.z]`
  - `go run ./cmd/omyaipc upgrade [--version x.y.z]`
  - `go run ./cmd/omyaipc rollback`
  - `go run ./cmd/omyaipc uninstall`

  Without `--version`, `install` and `upgrade` use the official `anomalyco/opencode` GitHub Releases API's latest release. The release must expose one exact `opencode-linux-x64.tar.gz` asset with valid size and SHA-256, and the download must match both. The staged binary runs `--version` in isolation and must report the resolved version before activation. The preview never pre-resolves `latest` to a real version and never displays an upstream SHA-256 digest; the binary's only on-host success artefact is a single stdout line that is the **emitted success evidence** (`installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`); the stdout line is plain evidence and stays plain evidence, never transformed by hand into a structured `install-receipt.json`, `install-lock.json`, or execution journal.
- Linux amd64, glibc, and non-root are required. The safety gate stops when OpenCode Desktop is installed at `/opt/OpenCode/ai.opencode.desktop`, the user has an active OpenCode or Desktop process, or `$HOME/.local/bin/opencode` isn't the managed activation link. OpenCode self-upgrade requires exiting the running session and switching to a fresh terminal; the active-process gate refuses in-session upgrades. OMyAIPC owns the handoff and does not hand self-upgrade to upstream; the skill walks through the handoff in `.opencode/skills/omyaipc-maintenance/references/safety.md`.
- The managed root is `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`; the activation link is `$HOME/.local/bin/opencode`. An upgrade keeps one previous binary. `rollback` swaps current and previous. `uninstall` removes the managed root and activation only, preserving OpenCode configuration, data, state, and cache. There's no purge.
- Strict `schema_version=1` validation for six documents: `catalog.json`, `desired-manifest.json`, `observed-report.json`, `canonical-plan.json`, `install-receipt.json`, `install-lock.json`. The CLI accepts the short kinds `catalog`, `manifest`, `observed`, `plan`, `receipt`, and `lock`; anything else is rejected as `unknown schema kind`. The validation output is transient stdout (`valid schema=<kind> path=<path>`).
- Go public scanning for credentials, identity, IP, absolute machine paths, raw logs, and forbidden roots, via `go run ./cmd/publicscan [root]`. Transient stdout, no on-disk artefact.
- Synthetic fixtures, negative fixtures, public documentation, provenance, and shared Go tests.
- A Phase 2 OMyAIPC workspace installer in `cmd/installer`. It installs a clean, complete public Mode B workspace at the default `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace` or at `<selected-parent>/OMyAIPC` from a bundled payload defined by the public export allowlist and SHA-256 manifest. The selected path and payload fingerprint are bound to the confirmation token. It creates `$HOME/.local/bin/omyaipc`, which executes `opencode <workspace>`, and an XDG desktop entry. It requires Linux amd64, glibc, and non-root execution. Existing OpenCode CLI and Go commands are reused unchanged; missing commands are bootstrapped for the current user from verified official release metadata. OpenCode Desktop is not installed. The installer has no version field, uses the `bundled payload` workspace selector, displays six preview fields, and requires final modal confirmation. It is workspace-first-install only, refuses overwrite, has no workspace upgrade or uninstall, and never ships private files.

The current version doesn't implement user-approved canonical plan generation, generic `apply`, generic `verify`, receipt-and-lock-based rollback, a multi-member lifecycle, a Phase 5 management GUI, an embedded Agent, an OMyAIPC-owned MCP server, or autonomous self-evolution. The Phase 2 installer is restricted to first installation of its bundled workspace and has no overwrite, workspace upgrade, workspace uninstall, remote release, receipt, or version behavior. The independent `cmd/omyaipc` remains the four-command OpenCode CLI manager. Sedimentation is currently **manual and human-reviewed**. `governance/public-export-allowlist.txt` and `scripts/export-public.sh` remain the explicit export boundary, and private files never enter the installer payload.

## Phase 0: Root and Public Export Stabilization, Current Gate

### Entry criteria

- The public core has been additively merged into the canonical root.
- The merge baseline and provenance record exist and identify the approved source boundary.
- Existing root maintenance rules and private local management remain authoritative.

### Deliverables

- Stable Chinese primary README and full English README with matching current and roadmap claims.
- Architecture, Doctor contract, project scope, and roadmap documents that agree on Linux-only policy and implementation status.
- Confirmed `governance/public-export-allowlist.txt` and `scripts/export-public.sh` as the current explicit public path policy and export operation. `tests/export-allowlist-test.sh` is the public-export test suite; refer to it as the whole suite, never as a brittle EXP range, because new regression cases are added without renaming.
- Deterministic publicscan, Markdown link, knowledge-base, and shared Go gate commands for the canonical root and the exported tree, run on every release QA. Markdown link checks belong to `scripts/omyaipc-verify-kb.sh`; `cmd/publicscan` does not own link integrity.
- A documented rollback procedure for an incomplete or bad export. It must preserve the canonical root, stop before commit when possible, and revert only the relevant committed change when needed.

### Exit criteria

- `tests/export-allowlist-test.sh` runs the entire test suite green on a fresh runner.
- Export contains only paths named by the allowlist and excludes private root data.
- Export passes `cmd/publicscan`, public safety fixtures, Markdown link checks (`bash scripts/omyaipc-verify-kb.sh`), and knowledge-base checks.
- `go test ./...`, `go vet ./...`, and `gofmt -l cmd internal` pass.
- Public and English documentation are structurally aligned, and every current claim is backed by code or tests.
- A failed export can be cleaned up without leaving temporary files or changing private root state.

### Dependencies

None. This phase is the gate for all later phases.

## Phase 1: Doctor Advice

Status: implemented by the current `scripts/doctor.sh --recommend` surface and `tests/doctor-test.sh` synthetic coverage.

### Entry criteria

- Phase 0 exit criteria pass.
- Doctor facts and JSON field meanings are stable under synthetic fixtures.
- The fact schema has a versioned rule set and no private data crosses the public boundary.

### Deliverables

- A deterministic assessment layer that consumes facts and emits a versioned, stably ordered assessment.
- Explicit assessment states for unsupported Linux requirements, missing tools, incomplete facts, network conditions, and resource observations.
- A recommendations layer that explains evidence, risk, missing prerequisites, and the user decision required.
- Tests showing that the same facts and rule version produce the same assessment and recommendations.
- Documentation that keeps facts, assessment, recommendations, and plan as four separate stages.

### Exit criteria

- `facts -> deterministic assessment -> recommendations` is reproducible on synthetic fixtures.
- Advice never performs a write, requests a secret value, or claims compatibility from command presence alone.
- Publicscan, Markdown link checks (`bash scripts/omyaipc-verify-kb.sh`), knowledge-base checks, and shared Go gates pass.
- The docs still say that user-approved plan generation is a later stage.

### Dependencies

Phase 0 and the current Doctor facts contract.

## Phase 2: OMyAIPC Workspace Bootstrap and OpenCode CLI Lifecycle

Status: the bundled public Mode B workspace installer and the minimal OpenCode CLI four-command manager are implemented as independent surfaces. The project-as-skill natural-language surface and the three-host adapters are also implemented. Wider declared-tools lifecycle and canonical-plan-driven approval remain future work.

### Entry criteria

- Phase 1 exit criteria pass.
- The recommendation schema can identify prerequisites without executing them.
- Workspace bootstrap works on supported Linux when OpenCode CLI and Go are either already available or downloadable from their official release sources.

### Delivered slice

- Project-as-skill natural-language entry point: `.opencode/skills/omyaipc-maintenance/SKILL.md` plus `references/onboarding.md`, `references/member-lifecycle.md`, `references/safety.md`, `references/troubleshooting.md`, `references/sedimentation.md`. Three-host adapters: OpenCode (canonical host, loads the skill directly), Claude Code (`CLAUDE.md` + `.claude/skills/omyaipc-maintenance/SKILL.md`), Codex (`AGENTS.md` + `.agents/skills/omyaipc-maintenance/SKILL.md`). Natural-language matching is model-mediated; explicit `/omyaipc-maintenance` or named skill selection is the deterministic fallback where the host supports it.
- Bundled OMyAIPC workspace first install at the default `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace` or at `<selected-parent>/OMyAIPC`, with `$HOME/.local/bin/omyaipc` and an XDG desktop entry. The selected path and payload fingerprint are bound to the confirmation token. Payload comes from the public export allowlist plus SHA-256 manifest and contains no private files. The workspace selector is `bundled payload`; there is no version field. Six-field preview and final modal confirmation are mandatory. Existing OpenCode CLI and Go commands are reused unchanged; missing commands receive a verified current-user bootstrap. OpenCode Desktop is not installed.
- Four direct OpenCode CLI commands, listed separately:
  - `go run ./cmd/omyaipc install [--version x.y.z]`
  - `go run ./cmd/omyaipc upgrade [--version x.y.z]`
  - `go run ./cmd/omyaipc rollback`
  - `go run ./cmd/omyaipc uninstall`

  `install` and `upgrade` resolve latest through the official `anomalyco/opencode` GitHub Releases API and accept an exact `--version x.y.z`. The release must provide one `opencode-linux-x64.tar.gz` asset with valid size and SHA-256; download size and SHA-256 are rechecked. The archive must contain exactly one regular executable named `opencode` at its root. The staged binary runs `--version` with isolated home/config/data/state/cache directories and must report the resolved exact version before activation.
- Linux amd64, glibc, non-root, no Desktop, no active OpenCode or Desktop process, and managed activation symlink are required; violations stop with `ErrSafety`.
- The managed root is `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`; activation is `$HOME/.local/bin/opencode`. Upgrade keeps one previous binary. `rollback` swaps current and previous. `uninstall` removes only the managed root and managed activation, preserving OpenCode configuration, data, state, and cache. There's no purge, no daemon, and no crash-transaction guarantee.
- Workspace installation is first-install only and refuses an existing target. Workspace overwrite, upgrade, and uninstall are not implemented. The four OpenCode CLI commands are not workspace lifecycle commands.

### Remaining Phase 2 work

- A lifecycle for declared tools beyond the bundled OMyAIPC workspace and OpenCode CLI, with explicit user checkpoints.
- A configurable model recommendation setting with GPT-5.6 Terra Fast or Kimi K3 preferred and GLM-5.2 fallback.
- A documented first-bootstrap path that may use an OpenCode free model when one is available, while making third-party availability and cost clear.
- Workspace-manager instructions for Codex and Claude Code after bootstrap. Their role remains governed review and operation through the shared contract. The three-host adapters are already in place; remaining work is runbook coverage and per-host onboarding examples.
- Wider Linux-only bootstrap packaging beyond the implemented bundled Mode B workspace installer, without placing credentials or real machine facts in the public root.

### Exit criteria

- A novice can first-install and open the bundled Mode B workspace on supported Linux without conversation memory.
- Every remaining lifecycle step has a declared input, approval point, expected evidence, verify step, and rollback reference.
- Codex and Claude Code can review the same workspace after bootstrap without creating a second source of truth.
- Missing or paid third-party model access produces a documented user-visible stop, not a hidden fallback promise.
- No unattended upgrade, cloud control plane, or remote coordination is introduced.

### Dependencies

Phase 0 for export and privacy gates, and Phase 1 for deterministic advice and prerequisites.

## Phase 3: Deterministic Go Check, Discover, Plan, Apply, Verify, and Rollback

### Entry criteria

- Phase 2 exit criteria pass.
- The six document Schemas and approval record shape are versioned and stable.
- Linux adapter behavior is represented by reviewed code and Schema-controlled data, never arbitrary inline execution text.

### Deliverables

- One Go engine with `check`, `discover`, `plan`, `apply`, `verify`, and `rollback` commands.
- `check` for strict Schema, dependency, safety, and provenance validation.
- `discover` for private observed reports only.
- `plan` for deterministic canonical plans from desired and observed inputs.
- `apply` for user-approved plans only, with one receipt per step.
- `verify` for comparison against the approved lock and a recorded result.
- `rollback` for dependency-reversed recovery from the install lock, with receipts for recovery steps.
- Synthetic end-to-end fixtures, injected failure cases, and repeatability tests.

### Exit criteria

- The full check, discover, plan, apply, verify, rollback flow passes on synthetic Linux fixtures.
- Repeating the same inputs produces the same plan and equivalent receipt and lock summaries.
- Approval cannot be skipped, and a client cannot bypass Schema, receipts, verify, or rollback.
- Injected failure exercises rollback and leaves an auditable private evidence trail.
- Public export and publicscan continue to exclude real observations, credentials, paths, and raw logs.
- No unattended upgrade or remote execution path exists.

### Dependencies

Phases 0, 1, and 2. This phase provides the shared core required by every future client.

## Phase 4: Governed Sedimentation and Self-Evolution

### Entry criteria

- Phase 3 produces stable receipts, locks, verify results, and rollback evidence.
- The knowledge-base ownership and append-only log rules are applied to OMyAIPC work.

### Deliverables

- Append-only operational logs with the five required sections: symptom or goal, investigation, operation, verification, and sedimentation.
- Typed knowledge pages with a single owner for each reusable fact.
- Declarative proposals derived from reviewed logs and knowledge, with provenance and rule version.
- Human review and signing before a proposal can change a declarative artifact or rule.
- Replay and rollback for proposals, configuration changes, and exported declarations.
- Tests that reject direct code mutation by the self-evolution path.

### Exit criteria

- The path is explicit and replayable: `logs -> knowledge -> declarative proposal -> human review/signing`.
- No autonomous code mutation is possible through an Agent, client, or scheduled task.
- Logs remain append-only, facts have one owner, and public export still excludes private evidence.
- A rejected or bad proposal can be reverted without rewriting history.

### Dependencies

Phase 3 for receipts and rollback evidence, plus Phase 0 for public export and knowledge-base gates.

## Phase 5: Standalone Linux GUI Using the Same Go Core

### Entry criteria

- Phase 3 shared Go engine is complete and stable.
- Phase 4 approval, receipt, verify, rollback, and sedimentation rules are testable.
- GUI requirements are mapped to existing Schema and engine contracts.

### Deliverables

- A standalone Linux GUI that displays Doctor facts, assessments, recommendations, plans, receipts, verify results, and rollback history.
- GUI actions that call the same Go engine used by CLI and other clients.
- Explicit approval screens and readable evidence for every future write path.
- Linux packaging and manual QA for supported Linux environments only.

### Exit criteria

- GUI and CLI produce equivalent contract outputs for the same inputs.
- GUI cannot write around Schema, approval, receipts, verify, or rollback.
- A failed action is visible and recoverable through the shared rollback path.
- No separate GUI business logic, background daemon, unattended upgrade, or non-Linux target is introduced.

### Dependencies

Phase 3 shared Go engine and Phase 4 governance. This phase is future work and is not a current product claim.

## Phase 6: Embedded Agent With Governance Constraints

### Entry criteria

- Phase 3 engine and Phase 4 sedimentation controls are complete.
- The approval, evidence, and rollback contracts have adversarial tests.
- Agent capabilities are limited to declared Schema operations.

### Deliverables

- An embedded Agent that uses the same Go engine and canonical root.
- Tool calls and proposals validated by Schema before any action is considered.
- Mandatory user approval for plan execution.
- Receipts for every applied step, verify after execution, and rollback from the install lock on failure.
- Agent audit records and refusal cases for schema violations, missing approval, absent evidence, and rollback failures.

### Exit criteria

- The Agent cannot bypass Schema, approval, receipts, verify, or rollback, even when prompted to do so.
- The Agent cannot mutate source code autonomously or write private evidence into public export.
- Adversarial tests cover prompt pressure, malformed data, missing approval, partial failure, and rollback.
- No cloud control plane, unattended upgrade, or cross-platform target is added.

### Dependencies

Phase 3 shared Go engine, Phase 4 governed sedimentation, and Phase 0 public export controls. The GUI is not a prerequisite.

## Phase 7: Community Release

### Entry criteria

- Phases 0 through 6 exit criteria pass, or a release decision explicitly excludes a later client and says so.
- Linux install, bootstrap, lifecycle, GUI, and Agent claims match verified code and tests.
- Public export, provenance, documentation, and governance are reviewed by maintainers and community contributors.

### Deliverables

- A reproducible Linux-only public export from the canonical root.
- Chinese primary documentation and structurally aligned full English documentation.
- Release artifacts, checksums, test evidence, and rollback instructions without credentials or real host facts.
- Contribution, security, data classification, and governance policies that match the current release.
- A community review window with recorded decisions and ownership for future sedimentation.

### Exit criteria

- The exported tree passes publicscan, Schema checks, Markdown link checks (`bash scripts/omyaipc-verify-kb.sh`), knowledge-base checks, `go test ./...`, `go vet ./...`, and formatting checks.
- Release notes distinguish implemented behavior from roadmap work and state Linux only forever.
- A bad release or export can be reverted without rewriting history or mutating private local management.
- Community feedback and unresolved gaps are recorded as reviewed decisions, not hidden in private logs.

### Dependencies

All preceding phases, with Phase 0 mandatory. Community release cannot make an unimplemented GUI, Agent, installer, advice layer, or apply path sound current by documentation alone.

## Work That Is Not Planned

The following are outside the product boundary:

- macOS, Windows, and cross-platform CI.
- Permanent free model or token access, bundled model access, or a promise about third-party quotas and costs.
- Cloud control planes, remote coordination, cross-organization synchronization, or background daemons.
- Unattended upgrades or execution without user approval.
- Public export of real observed reports, receipts, locks, runtime logs, credentials, identities, or machine paths.
- Autonomous source-code mutation by sedimentation, a client, a GUI, or an Agent.
- An OMyAIPC-owned MCP server that acts as an authorization boundary or performs writes. If an MCP adapter ever ships, it must be typed read-only discovery/status only, and the canonical skill remains the routing and confirmation surface.
