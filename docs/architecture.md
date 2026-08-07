# OMyAIPC Architecture

This document describes the current canonical root and the long-term Linux-only design. Current implementation and roadmap work are labeled separately. The current write surface is a narrow OpenCode CLI binary lifecycle. The shared multi-member Go engine remains a target, not a current capability.

## Scope Lock

OMyAIPC is Linux only forever. macOS and Windows aren't supported and aren't future targets. The project won't add cross-platform CI. The current lifecycle is limited to the OpenCode CLI Linux x64 binary. A standalone Linux GUI, an embedded Agent, a general installer, Desktop management, other-tool lifecycle support, and generic plan execution remain future work.

OpenCode is the first prerequisite and bootstrap workspace manager. After bootstrap, Codex and Claude Code are supported workspace managers for the same canonical root. They may read documents and run gates. Their workspace-manager role doesn't add lifecycle permissions or turn the narrow OpenCode CLI commands into the future Schema, approval, receipt, verify, and rollback engine.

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

The allowlist and export script are the current explicit boundary. `tests/export-allowlist-test.sh` covers dry-run, poisoned allowlist, private-root rejection, and post-export publicscan. Release QA still runs EXP-001 through EXP-004 and records the receipt in private local management.

## Public Core

The public core currently contains:

- `schema_version=1` Schemas for catalog, desired-manifest, observed-report, canonical-plan, install-receipt, and install-lock.
- `cmd/schema-check` and the `internal/schema`, `internal/config`, and `internal/catalog` validation packages.
- `cmd/publicscan` and `internal/publicscan` for credentials, identity, IP, absolute machine path, raw log, and forbidden-root checks.
- `cmd/omyaipc` and `internal/opencode` for the minimal OpenCode CLI binary lifecycle described below.
- Synthetic positive and negative fixtures, regression tests, and reproducible Go gates.
- Reviewed governance and product documentation, including [PROJECT.md](../PROJECT.md), [README.md](../README.md), [README.en.md](../README.en.md), and [docs/provenance.md](provenance.md).

Public documents use abstract placeholders such as `<home>`, `<user>`, `<hostname>`, and `<private-ip>`. Real observed reports, machine paths, raw logs, sessions, credentials, and runtime evidence stay outside the public boundary. The data categories are defined in [DATA-CLASSIFICATION.md](../DATA-CLASSIFICATION.md).

## Private Local Management

Private local management is the only place for real machine observations and execution evidence. It may contain:

- Real `observed-report` data, tool versions, installation state, and local paths.
- The current OpenCode CLI manager's binary state under `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`, with current, one previous binary, and minimal version state.
- Local receipts and locks produced by a future generic execution engine.
- Runtime logs, sessions, caches, debugging artifacts, and model call records.
- Credentials and local credential references. Public documents never contain their values.

The current activation link is `$HOME/.local/bin/opencode`. OpenCode's own configuration, data, state, and cache remain outside the manager root and survive `uninstall`. Private data is not a second public source of truth. It is local evidence used to produce a reviewable summary or, in a future phase, a user-approved plan. A summary may cross the export boundary only after allowlist and publicscan checks.

## Doctor Today

The current Doctor entry point is `scripts/doctor.sh`. It is a read-only shell probe with text and JSON output. It collects OS support, architecture, Linux system fields, CPU, memory, swap, storage, GPU, command visibility, Git, Go, network, proxy presence, and collection status. Synthetic tests cover Linux, unsupported non-Linux, offline collection, and GPU fixtures.

Doctor currently implements facts and collection status, and `--recommend` adds deterministic assessment and recommendations from the same facts. It doesn't implement user-approved plan generation, lifecycle execution, installation, verification, rollback, a GUI, or an Agent. The separate `cmd/omyaipc` lifecycle commands aren't Doctor actions and aren't generated from Doctor output. The full contract is in [docs/doctor-contract.md](doctor-contract.md).

The long-term Doctor flow is:

```text
facts
  -> deterministic assessment
  -> recommendations
  -> user-approved plan
```

The facts, deterministic assessment, and recommendations layers are current through the read-only `--recommend` surface. User-approved plan generation and all generic lifecycle execution layers require their own schemas, deterministic rules, tests, and review before they can be described as implemented.

## OpenCode CLI Lifecycle Today

The current write path is exactly four direct commands:

```text
go run ./cmd/omyaipc install [--version x.y.z]
go run ./cmd/omyaipc upgrade [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

For `install` and `upgrade`, an omitted `--version` selects the latest release from the official `anomalyco/opencode` GitHub Releases API. An optional `--version x.y.z` selects only the exact matching tag and version. The release must expose one exact `opencode-linux-x64.tar.gz` asset with valid size and SHA-256 metadata. The download must match both. Extraction accepts exactly one regular executable named `opencode` at the archive root. The staged binary runs `--version` with isolated home, config, data, state, and cache directories, and its reported version must match the resolved release before activation.

Every command requires Linux amd64, glibc, and non-root execution. It stops if OpenCode Desktop is installed, if the same user has an active OpenCode or Desktop process, or if `$HOME/.local/bin/opencode` exists but isn't the managed current symlink. These are safety blockers, not warnings.

`install` creates current and the activation link. `upgrade` verifies current, stages the requested release, moves current to the single previous slot, and activates the verified release. `rollback` swaps current and previous after verifying both. There is no multi-version history. `uninstall` removes the managed root and managed activation only, preserving OpenCode configuration, data, state, and cache. There is no purge.

This lifecycle isn't the generic engine described below. It has no `plan`, `apply`, approval record, receipts, install lock, execution journal, daemon, Desktop management, other-tool support, general verify, or data rollback. Its detected failure paths attempt local restoration, but it doesn't promise transaction recovery after a process crash or power loss.

## Clients and Roles

| Client | Current role | Future role |
|---|---|---|
| OpenCode | First workspace manager for reading, bootstrap, and public checks. Its CLI binary can be managed by the separate four-command lifecycle | Client of approved multi-member lifecycle workflows |
| Codex | Supported workspace manager after bootstrap for review and gates | Additional client for approved lifecycle workflows |
| Claude Code | Supported workspace manager after bootstrap for review and gates | Additional client for approved lifecycle workflows |
| Standalone Linux GUI | Not implemented | Client of the shared Go engine, with no separate business rules |
| Embedded Agent | Not implemented | Governed client that can't bypass Schema, approval, receipts, verify, or rollback |

The first bootstrap may use a free model currently available through OpenCode. Availability and cost are third-party facts, not project promises. The configurable recommendation is GPT-5.6 Terra Fast or Kimi K3 as the preferred management model, with GLM-5.2 as fallback. No model access is bundled, and free access is never promised.

## Shared Go Engine

The long-term design has one multi-member Go engine for `check`, `discover`, `plan`, `apply`, `verify`, and receipt-and-lock-based `rollback`. It isn't current. Today's Go surface includes the Schema checker, public scanner, test suite, and the narrow OpenCode CLI binary manager. `cmd/omyaipc` doesn't consume a canonical plan or produce approval evidence, receipts, install locks, or a journal, so it must not be presented as the general engine. `scripts/doctor.sh` remains the separate read-only fact collector.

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

Operations are recorded in append-only `logs/`. Reusable lessons move from logs to typed `knowledge`, then to a declarative proposal. A proposal requires human review and signing before it can change a declarative artifact or rule. Autonomous code mutation is never allowed.

Every future generic lifecycle change must preserve the sequence Schema -> approval -> receipts -> verify -> rollback. The current OpenCode CLI commands don't implement that sequence and don't claim its guarantees. If a change or export is bad, stop before commit when possible. If a bad change was committed, revert the relevant commit without rewriting history. Rollback evidence stays private unless a reviewed abstract summary is allowlisted.

## Shared Gates

The shared Go gates for the public core are:

```text
go test ./...
go vet ./...
gofmt -l cmd internal
go run ./cmd/schema-check <kind> <fixture>
go run ./cmd/publicscan <public-target>
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/omyaipc-verify-kb.sh
```

A docs-only change has no production behavior delta. It uses deterministic content assertions for required current versus roadmap claims, plus publicscan, link checks, and knowledge-base checks. Behavior changes require the relevant failing test, implementation, and surface verification.

## Provenance

The public source and additive merge boundary are recorded in [docs/provenance.md](provenance.md). The provenance record is evidence, not a license to export private root content.

## Roadmap Boundary

The phase gates and dependencies are specified in [docs/roadmap.md](roadmap.md). No future phase may turn a roadmap item into a current claim before its exit criteria, tests, publicscan, link checks, knowledge-base checks, and Linux-only policy review pass.
