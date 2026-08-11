# OMyAIPC Architecture

This document describes the current canonical root and the long-term Linux-only design. Current implementation and roadmap work are labeled separately.

The current user-facing surfaces are the **project-as-skill** natural-language entry point and the Phase 2 bundled Mode B workspace installer. OpenCode loads the canonical skill at `.opencode/skills/omyaipc-maintenance/SKILL.md`; Claude Code and Codex reach the same skill through thin adapters. `cmd/installer` first-installs OMyAIPC as a clean public workspace, reuses existing OpenCode CLI and Go commands, and can bootstrap either missing command for the current user from verified official release metadata. OpenCode Desktop is never installed. Independently, `cmd/omyaipc` exposes install, upgrade, rollback, and uninstall as four separate commands for later OpenCode CLI lifecycle operations. The shared multi-member Go engine remains a target, not a current capability.

## Scope Lock

OMyAIPC is Linux only forever. macOS and Windows aren't supported and aren't future targets. The project won't add cross-platform CI. Current writes consist of the narrow bundled Mode B workspace installer and the independent OpenCode CLI Linux x64 lifecycle. A standalone Linux management GUI, an embedded Agent, a general multi-member installer, Desktop management, other-tool lifecycle support, generic plan execution, a current OMyAIPC MCP server, and autonomous self-evolution remain future work.

OpenCode is the canonical host for the project-as-skill: it loads `.opencode/skills/omyaipc-maintenance/SKILL.md` directly. Claude Code reaches the same skill through `CLAUDE.md` (which imports `AGENTS.md`) plus `.claude/skills/omyaipc-maintenance/SKILL.md`. Codex reaches it through `AGENTS.md` plus `.agents/skills/omyaipc-maintenance/SKILL.md`. The contract enforced by `internal/skillcheck` is: frontmatter bytes between the canonical file and each adapter are byte-exact; each adapter body exactly equals its host-specific minimal pointer body. None of these hosts or the workspace installer turn the narrow OpenCode CLI lifecycle into the future Schema, canonical-plan, receipt, verify, and lock engine.

The skill recognises three workspace states:

- **Mode A — Private canonical workspace.** Both canonical-private markers are present on this checkout: `inventory.md` AND `.opencode/skills/aitools-maintenance/`. Per-member `README.md`, `<member>/knowledge/`, and `logs/` are expected. The local-first `aitools-maintenance` skill also applies.
- **Mode B — Public clone.** Neither canonical-private marker is present AND the checkout is clean public. Ordinary `.git` repository metadata is allowed; it is VCS bookkeeping, not private residue. Private residue includes `.omo/`, `.evidence/`, `private-state/`, `logs/`, member `knowledge.md` or `knowledge/`, sibling `.opencode/` content outside the canonical public skill, `backups`/`runtime`, and private top-level tool trees. Mode B carries none of those private paths. Per-member public facts come from `members/<id>/README.md`; private evidence lives outside the checkout at a user-chosen `<placeholder>/evidence/...` path. The exported tree excludes `.git/`; that export rule is enforced by `tests/export-allowlist-test.sh`, not by `cmd/publicscan`.
- **Mode C — Incomplete or mixed.** Anything else: only one of the canonical-private markers present, neither present but with private residue, partial inventory, or any other sign that the workspace is neither cleanly Mode A nor cleanly Mode B. The skill stops and asks the user to confirm the mode before any write; in Modes A and B the skill reads only what is actually present and never invents the missing private files. `scripts/omyaipc-verify-kb.sh` itself raises an "incomplete private root" or "unknown project root" error when its own mode check disagrees.

## One Canonical Root

The root workspace is authoritative. It has two data boundaries:

```text
Canonical root workspace
|
+-- Public core, safe to export
|   +-- Go Schema and public-safety gates
|   +-- synthetic fixtures and tests
|   +-- product, architecture, roadmap, and governance docs
|   +-- reviewed member and catalog descriptions
|
+-- Private local management, never exported
    +-- real observed reports and tool state
    +-- local plan, receipt, lock, and rollback evidence
    +-- runtime logs, sessions, caches, and machine facts
    +-- credentials and credential references

Current export boundary:
  governance/public-export-allowlist.txt
  scripts/export-public.sh
  tests/export-allowlist-test.sh
```

The allowlist and export script are the current explicit boundary. `tests/export-allowlist-test.sh` is the public-export test suite; refer to it as the complete suite and never by a brittle EXP range or count, because new regression cases are added without renaming. Release QA must rerun the complete suite. The test script's stdout is plain evidence; the user may keep their own copy of that stdout in a private evidence root, but it remains a plain line, not a structured `install-receipt.json` or `install-lock.json`. No script or agent transforms the export stdout into a structured receipt or lock today; structured artefacts land only with the Phase 3 Go engine, which is not implemented.

There is no `security/` directory in the public core. Public credential and security questions route to [`SECURITY.md`](../SECURITY.md) and the user's private evidence root; the project never invents a `security/` path in the repo.

## Public Core

The public core currently contains:

- `schema_version=1` Schemas for six document kinds: `catalog.json`, `desired-manifest.json`, `observed-report.json`, `canonical-plan.json`, `install-receipt.json`, `install-lock.json`.
- `go run ./cmd/schema-check <kind> <path>` and the `internal/schema`, `internal/config`, and `internal/catalog` validation packages. The CLI accepts the short kinds `catalog`, `manifest`, `observed`, `plan`, `receipt`, and `lock`; anything else is rejected as `unknown schema kind`. The output is transient stdout (`valid schema=<kind> path=<path>`); no on-disk receipt is written.
- `go run ./cmd/publicscan [root]` and `internal/publicscan` for credentials, identity, IP, absolute machine path, raw log, and forbidden-root checks. Transient stdout, no on-disk artefact.
- `cmd/omyaipc` and `internal/opencode` for the minimal OpenCode CLI binary lifecycle described below. The lifecycle's only on-host success artefact is a single stdout line: `installed <v> sha256:<64hex>`, `upgraded <v> sha256:<64hex>`, `rolled back to <v>`, or `uninstalled`. The `sha256:<64hex>` is reported only for `install` and `upgrade` because they re-fetch an asset; `rollback` swaps two already-staged binaries and `uninstall` removes the managed root, so neither reports a digest. No structured `install-receipt.json`, `install-lock.json`, or execution journal is written today.
- `cmd/installer` for first installation of the bundled public Mode B workspace. Its payload is exactly the public export allowlist content described by a SHA-256 manifest; private files never ship. It has no version field or remote release selector.
- Synthetic positive and negative fixtures, regression tests, and reproducible Go gates.
- The project-as-skill host entry surfaces: `AGENTS.md` (OpenCode always-on thin summary), `CLAUDE.md` (Claude Code entry that imports `AGENTS.md`), the canonical skill at `.opencode/skills/omyaipc-maintenance/SKILL.md` plus its `references/` sub-pages, and the two thin adapters at `.claude/skills/omyaipc-maintenance/SKILL.md` and `.agents/skills/omyaipc-maintenance/SKILL.md`. All five entry surfaces ship with the public export.
- Reviewed governance and product documentation, including [PROJECT.md](../PROJECT.md), [README.md](../README.md), [README.en.md](../README.en.md), and [docs/provenance.md](provenance.md). There is no `security/` directory in the public core; credentials and security questions route to [`SECURITY.md`](../SECURITY.md).

Public documents use abstract placeholders such as `<home>`, `<user>`, `<hostname>`, and `<private-ip>`. Real observed reports, machine paths, raw logs, sessions, credentials, and runtime evidence stay outside the public boundary. The data categories are defined in [DATA-CLASSIFICATION.md](../DATA-CLASSIFICATION.md).

The three-host natural-language entry (`AGENTS.md`, `CLAUDE.md`, the canonical skill, and the two thin adapters) is always-on for both the canonical workspace and a public clone. The skill reads only what actually exists in the current workspace; in Mode B it routes the user to `members/<id>/README.md` and a private evidence root outside the checkout, never inventing the missing private files.

## Private Local Management

Private local management is the only place for real machine observations and execution evidence. It may contain:

- Real `observed-report` data, tool versions, installation state, and local paths.
- The current OpenCode CLI manager's binary state under `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`, with current, one previous binary, and minimal version state.
- A workspace installed by `cmd/installer` at the default `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace` or at `<selected-parent>/OMyAIPC`, plus `$HOME/.local/bin/omyaipc` and an XDG desktop entry. The installed workspace is clean public Mode B state, not private local management data.
- Local receipts and locks produced by a future generic execution engine.
- Runtime logs, sessions, caches, debugging artifacts, and model call records.
- Credentials and local credential references. Public documents never contain their values.

The current activation link is `$HOME/.local/bin/opencode`. OpenCode's own configuration, data, state, and cache remain outside the manager root and survive `uninstall`. Private data is not a second public source of truth. It is local evidence used to produce a reviewable summary or, in a future phase, a user-approved plan. A summary may cross the export boundary only after allowlist and publicscan checks.

## Doctor Today

The current Doctor entry point is `scripts/doctor.sh`. It is a read-only shell probe with text and JSON output. It collects OS support, architecture, Linux system fields, CPU, memory, swap, storage, GPU, command visibility, Git, Go, network, proxy presence, and collection status. Synthetic tests cover Linux, unsupported non-Linux, offline collection, and GPU fixtures.

Doctor currently implements facts and collection status, and `--recommend` adds deterministic assessment and recommendations from the same facts. It doesn't implement user-approved plan generation, lifecycle execution, installation, verification, rollback, a GUI, or an Agent. The separate `cmd/omyaipc` lifecycle commands aren't Doctor actions and aren't generated from Doctor output. The skill calls `./scripts/doctor.sh` (with or without `--json`/`--recommend`) as part of its verification surface; the skill never invents a fact and never asks Doctor to write. The full contract is in [docs/doctor-contract.md](doctor-contract.md).

The long-term Doctor flow is:

```text
facts
  -> deterministic assessment
  -> recommendations
  -> user-approved plan
```

The facts, deterministic assessment, and recommendations layers are current through the read-only `--recommend` surface. User-approved plan generation and all generic lifecycle execution layers require their own schemas, deterministic rules, tests, and review before they can be described as implemented.

## OpenCode Lifecycle Today

The current OpenCode CLI lifecycle is independent from the workspace installer and exposes exactly four direct commands:

```text
go run ./cmd/omyaipc install   [--version x.y.z]
go run ./cmd/omyaipc upgrade   [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

For `install` and `upgrade`, an omitted `--version` selects the latest release from the official `anomalyco/opencode` GitHub Releases API. An optional `--version x.y.z` selects only the exact matching tag and version. The release must expose one exact `opencode-linux-x64.tar.gz` asset with valid size and SHA-256 metadata. The download must match both. Extraction accepts exactly one regular executable named `opencode` at the archive root. The staged binary runs `--version` with isolated home, config, data, state, and cache directories, and its reported version must match the resolved release before activation.

The preview never pre-resolves `latest` to a real version and never displays an upstream SHA-256 digest. None of those values appear in the preview; they are resolved and verified against the live release metadata only during execution. The binary discloses them on stdout: `installed <v> sha256:<64hex>` for a fresh install, `upgraded <v> sha256:<64hex>` for an upgrade, `rolled back to <v>` for `rollback`, and `uninstalled` for `uninstall`. The skill relays that stdout line back to the user. The stdout line is plain evidence and stays plain evidence; the user (or any agent) does not transform it into a structured `install-receipt.json`, `install-lock.json`, or execution journal. There is no automatic writer of those JSON artefacts today; structured receipts and locks land only with the Phase 3 Go engine, which is not implemented.

Every command requires Linux amd64, glibc, and non-root execution. It stops if OpenCode Desktop is installed at `/opt/OpenCode/ai.opencode.desktop`, if the same user has an active OpenCode or Desktop process, or if `$HOME/.local/bin/opencode` exists but isn't the managed current symlink. These are safety blockers, not warnings. The skill does not uninstall Desktop for the user, does not relink `$HOME/.local/bin/opencode`, and does not kill the user's opencode process in order to satisfy the gate; the gate is a refusal.

`install` creates current and the activation link. `upgrade` verifies current, stages the requested release, moves current to the single previous slot, and activates the verified release. `rollback` swaps current and previous after verifying both. There is no multi-version history. `uninstall` removes the managed root and managed activation only, preserving OpenCode configuration, data, state, and cache. There is no purge. The four subcommands are listed separately throughout the docs; they are never compressed into a single composite verb like `install|upgrade|rollback|uninstall`. `install` additionally rejects residual `current` / `previous` / `state` / `activation` as `ErrSafety`; the recovery path is `go run ./cmd/omyaipc uninstall` (which clears the whole managed root) or finishing a pending `upgrade` / `rollback`.

The lifecycle's safety gate is run **once, before staging the release** — not rechecked immediately before each write. The binary exposes the four outcomes on stdout as the **emitted success evidence**: `installed <v> sha256:<64hex>`, `upgraded <v> sha256:<64hex>`, `rolled back to <v>`, `uninstalled`. After the binary prints its line, the user verifies the new binary with `<new-path> --version` (which reports only the OpenCode version, e.g. `opencode <v>`; the digest was already disclosed by the lifecycle's stdout line). The stdout line is plain evidence and stays plain evidence; the user does not transform it into a structured `install-receipt.json` or `install-lock.json` by hand.

OpenCode self-upgrade requires exiting the running OpenCode session and switching to a fresh terminal. The lifecycle cannot replace the binary that is currently executing it; the active-process safety gate blocks in-session upgrades. OMyAIPC owns the handoff end-to-end: quit OpenCode → open a new terminal → run `go run ./cmd/omyaipc upgrade ...`, which prints `upgraded <v> sha256:<64hex>` → run `<new-path> --version`, which reports only the OpenCode version → restart OpenCode. OMyAIPC does not hand self-upgrade to upstream or to any external Agent. The full handoff is documented in [`.opencode/skills/omyaipc-maintenance/references/safety.md`](../.opencode/skills/omyaipc-maintenance/references/safety.md).

This lifecycle isn't the generic engine described below. It has no `plan`, `apply`, approval record, receipts, install lock, execution journal, daemon, Desktop management, other-tool support, general verify, or data rollback. Its detected failure paths attempt local restoration, but it doesn't promise transaction recovery after a process crash or power loss. The lifecycle writes no structured JSON on success; its stdout line is the emitted success evidence and remains plain evidence. Managed binaries and `state.json` are operational state, not receipts.

## Workspace Installer Today

`cmd/installer` first-installs OMyAIPC itself and can bootstrap missing OpenCode CLI and Go commands for the current user. Its bundled workspace payload is derived from the public export allowlist and covered by a SHA-256 manifest. A successful first install creates a clean, complete public Mode B workspace at the default `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace` or at an `OMyAIPC` child of a user-selected existing parent, `$HOME/.local/bin/omyaipc` that executes `opencode <workspace>`, and an XDG desktop entry. The resolved destination and payload fingerprint are bound to the one-use confirmation token; a custom install stages on the selected parent filesystem before no-replace activation.

The installer requires Linux amd64, glibc, and non-root execution. Existing OpenCode CLI and Go commands are reused unchanged; missing commands are downloaded from the official GitHub/go.dev release metadata, checked by size and SHA-256, and activated only for the current user. OpenCode Desktop is not installed. The installer has no version field and its workspace selector remains `bundled payload`. The client displays six preview fields and requires preview confirmation followed by a final modal confirmation before writing.

This installer is first-install only for the OMyAIPC workspace. It refuses existing workspace or activation targets and does not overwrite them. It has no workspace upgrade or uninstall operation, no workspace remote-release behavior, and no structured receipt. One-time prerequisite bootstrap does not add OpenCode upgrade, rollback, uninstall, Desktop management, or Go upgrade/uninstall controls to the installer. Private files are excluded by the public export boundary and never ship in the payload.

## Clients and Roles

| Client | Current role | Future role |
|---|---|---|
| OpenCode | Canonical host. Loads `.opencode/skills/omyaipc-maintenance/SKILL.md` directly. Its CLI binary is the only target of the current four-command lifecycle | Client of approved multi-member lifecycle workflows |
| Claude Code | Reads `CLAUDE.md` (which imports `AGENTS.md`), then loads `.claude/skills/omyaipc-maintenance/SKILL.md` (thin pointer) to reach the canonical skill. Same execution reach as any other host; reading, reviewing, and running gates | Additional client for approved lifecycle workflows |
| Codex | Loads `.agents/skills/omyaipc-maintenance/SKILL.md` (thin pointer) to reach the canonical skill. Same execution reach as any other host | Additional client for approved lifecycle workflows |
| OMyAIPC workspace installer | Phase 2 first-install client for a bundled clean Mode B workspace; six-field preview and final modal confirmation required | Remains a first-bootstrap client, not the Phase 5 manager |
| Standalone Linux management GUI | Not implemented | Client of the shared Go engine, with no separate business rules |
| Embedded Agent | Not implemented | Governed client that can't bypass Schema, approval, receipts, verify, or rollback |
| MCP server (OMyAIPC-owned) | Not implemented. MCP appears in this repo only as an unrelated general-purpose tool catalog (`mcp/`) | A possible future typed read-only discovery/status adapter. Never an authorization boundary, never an unattended write path |

Natural-language matching is mediated by the model. Where the host supports explicit named-skill selection (OpenCode's `/omyaipc-maintenance` or the skill name), that selection is a deterministic fallback that bypasses the model's routing decision. None of the current hosts add lifecycle permissions or turn the narrow OpenCode CLI commands into the future Schema, approval, receipt, verify, and rollback engine.

The first bootstrap may use a free model currently available through OpenCode. Availability and cost are third-party facts, not project promises. The configurable recommendation is GPT-5.6 Terra Fast or Kimi K3 as the preferred management model, with GLM-5.2 as fallback. No model access is bundled, and free access is never promised.

## Shared Go Engine

The long-term design has one multi-member Go engine for `check`, `discover`, `plan`, `apply`, `verify`, and receipt-and-lock-based `rollback`. It isn't current. Today's Go surface includes the Schema checker, public scanner, test suite, and the narrow OpenCode CLI binary manager. `cmd/omyaipc` doesn't consume a canonical plan or produce approval evidence, receipts, install locks, or a journal, so it must not be presented as the general engine. Its only on-host success artefact is a single stdout line (`installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`). `scripts/doctor.sh` remains the separate read-only fact collector.

The future engine must satisfy these invariants:

1. `check` accepts only known Schema shapes and rejects unknown or unsafe fields.
2. `discover` writes real observations only to private local management.
3. `plan` is deterministic for the same desired state, observed state, and rule version.
4. `apply` is allowed only for a user-approved canonical plan.
5. Each applied step produces a receipt, and the final state produces a lock.
6. `verify` compares observed state with the approved lock and records the result.
7. `rollback` uses the lock and reverses dependencies in a recorded order.
8. No client, GUI, or Agent can insert unreviewed execution data or skip a gate.

The engine will not accept inline execution fields, hidden remote pulls, credentials in source, or unattended upgrades. Adapter behavior must be represented by reviewed code and Schema-controlled data, not arbitrary text embedded in a manifest.

## Future Generic Data Flow

```text
Public desired-manifest + private observed-report
                    |
                    v
          shared Go check and plan
                    |
                    v
           user-approved canonical plan
                    |
                    v
       shared Go apply, verify, and rollback
             |                 |
             v                 v
       step receipts       final install lock

Public export: reviewed public core only
Private local management: real observations and evidence only
```

This diagram is a future contract, not the data flow of the current four-command CLI. The same data shapes will be used by OpenCode, Codex, Claude Code, the future Linux GUI, and the future embedded Agent. Clients will be presentation and approval surfaces. The generic Go engine will own validation, ordering, receipts, verification, and lock-based rollback.

## Governance and Sedimentation

Operations are recorded in append-only `logs/`. Reusable lessons move from logs to typed `knowledge`, then to a declarative proposal. A proposal requires human review and signing before it can change a declarative artifact or rule. Autonomous code mutation is never allowed. **Sedimentation is currently manual and human-reviewed**: the agent writes no source code, no skill content, no JSON document, and no script as a response to a `logs/` entry; the human signs and the human edits. A signed proposal approves the rule change, but every new session and every new implementation step still needs a fresh six-field preview and an explicit same-session confirmation before any executable write.

Every future generic lifecycle change must preserve the sequence Schema -> approval -> receipts -> verify -> rollback. The current OpenCode CLI commands don't implement that sequence and don't claim its guarantees; in particular, they don't claim receipt-based rollback or a journal, and any structured-receipt language about the current four-command lifecycle is wrong. If a change or export is bad, stop before commit when possible. If a bad change was committed, revert the relevant commit without rewriting history. Rollback evidence stays private unless a reviewed abstract summary is allowlisted.

## Scripts-and-Skill Decision

The current OMyAIPC surface is intentionally **scripts plus the skill**, not a current MCP server, not a daemon, and not an Agent process. That decision is deliberate:

- The skill owns natural-language routing and OpenCode CLI preview/confirmation. The Phase 2 installer separately owns its in-app bundled-workspace preview and final modal confirmation.
- The deterministic surfaces are `scripts/`, the workspace packaging and SHA-256 manifest consumed by `cmd/installer`, and the independent `internal/opencode` lifecycle used by `cmd/omyaipc`. Workspace installation and OpenCode CLI lifecycle semantics must not be merged in prose.
- No current MCP server of OMyAIPC's own. A future MCP is possible only as a typed read-only discovery/status adapter that surfaces what Doctor and the public gates already produce. It must never become an authorization boundary, never approve a write, and never execute a lifecycle step.
- No daemon, no background poller, no scheduled upgrade. Every state change starts from a user-initiated skill-host session or a user-launched installer, followed by confirmation in that same client session.

This choice keeps the safety envelope readable: the skill confirms OpenCode CLI operations, while the installer confirms only first installation of the bundled Mode B workspace and never touches managed OpenCode state.

## Shared Gates

The shared Go gates for the public core are:

```text
go test ./...
go vet ./...
gofmt -l cmd internal
go run ./cmd/schema-check <kind> <fixture>
go run ./cmd/publicscan [root]
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
./scripts/omyaipc-verify-kb.sh
./scripts/export-public.sh
bash tests/export-allowlist-test.sh
```

`go test ./...` runs only the `cmd/` and `internal/` Go test suite, including the `internal/skillcheck` structural assertions for the canonical skill and the two adapters; it does NOT replace `cmd/publicscan` over real content, the live safety gate in `cmd/omyaipc`, or the public-export test suite. The other lines are read-only verifications whose output is transient stdout; capturing that stdout into a private evidence root is a manual act that preserves the plain-line form (no transformation into structured artefacts). A docs-only change has no production behavior delta. It uses deterministic content assertions for required current versus roadmap claims, plus publicscan, Markdown link checks (`bash scripts/omyaipc-verify-kb.sh` owns link integrity), and knowledge-base checks. Behavior changes require the relevant failing test, implementation, and surface verification.

## Provenance

The public source and additive merge boundary are recorded in [docs/provenance.md](provenance.md). The provenance record is evidence, not a license to export private root content.

## Roadmap Boundary

The phase gates and dependencies are specified in [docs/roadmap.md](roadmap.md). No future phase may turn a roadmap item into a current claim before its exit criteria, tests, publicscan, Markdown link checks (`bash scripts/omyaipc-verify-kb.sh`), knowledge-base checks, and Linux-only policy review pass.
