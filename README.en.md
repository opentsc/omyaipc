# OMyAIPC, English README

> OMyAIPC is a local tool workspace for Linux AI mini PCs. The current version provides read-only Doctor facts, deterministic assessment/recommendations under `--recommend`, and a four-command lifecycle that manages only the OpenCode CLI binary. The general plan and execution engine, GUI, and Agent remain roadmap work.

**The platform boundary is fixed: Linux only forever.** OMyAIPC will never support macOS or Windows, and it will not add cross-platform CI. The Chinese README is the primary entry point. This is the full English README. See [`README.md`](README.md).

## Why OMyAIPC

Running an AI toolchain across multiple Linux AI mini PCs usually means a pile of ad-hoc shell commands, configuration scattered across home directories, and critical facts living only in the operator's head. It's hard to reproduce, and there's nothing to roll back to. OMyAIPC narrows that surface on purpose:

- **Real host facts stay local.** Architecture, distribution, disk, GPU, and tool visibility are read on the host only. Nothing is uploaded, nothing is committed. Public export allows synthetic data, abstract paths, and reviewed product docs.
- **Every write is an explicit user command, never a silent change.** The current write path is the Doctor report plus the four OpenCode CLI lifecycle commands. No background daemon, no unattended upgrade.
- **State is verifiable and reversible.** Downloads check size and SHA-256. Archives must contain exactly one `opencode` executable. The staged binary reports its exact version in isolated directories before activation. `rollback` swaps current with the one previous binary.
- **The boundary is written down, not implied.** The roadmap lists what's not yet implemented. OMyAIPC doesn't quietly grow into a general execution engine, GUI, or Agent.

## The three-step workflow today

1. **Run Doctor for facts and recommendations.** On a Linux host, run `./scripts/doctor.sh` or `./scripts/doctor.sh --recommend` for a read-only snapshot with deterministic assessment and recommendations. Doctor doesn't write, doesn't install, and doesn't ask for credentials.
2. **Manage the OpenCode CLI binary with explicit commands** (optional). On the same host, run `go run ./cmd/omyaipc install|upgrade|rollback|uninstall [--version x.y.z]` directly. Omitting `--version` selects latest; providing one pins the exact version. Each step verifies SHA-256 before activation.
3. **Re-run Doctor to verify, and roll back if needed.** After the lifecycle step, re-run `./scripts/doctor.sh` and confirm the facts changed as expected. Run `go test ./...` and the shared Go gates to confirm they're still green. If you're not happy, use `rollback` for the binary, or revert the relevant commit or export result for documentation or export problems.

## Quick Links

- Product scope and governance: [PROJECT.md](PROJECT.md)
- Architecture and public/private boundaries: [docs/architecture.md](docs/architecture.md)
- Detailed roadmap: [docs/roadmap.md](docs/roadmap.md)
- Doctor contract: [docs/doctor-contract.md](docs/doctor-contract.md)
- Merge provenance: [docs/provenance.md](docs/provenance.md)
- Contributions: [CONTRIBUTING.md](CONTRIBUTING.md)
- Data classification: [DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)
- Security policy: [SECURITY.md](SECURITY.md)

## What It Is

OMyAIPC is a local Linux workspace and management contract for AI tools. Its long-term design separates desired state, machine facts, deterministic plans, and execution evidence into reviewable data shapes. The goal is a tool manager with a clear privacy boundary, explicit user approval, verifiable receipts, and rollback records. The current write path is limited to the minimal OpenCode CLI binary lifecycle. General planning, approval, receipt, and lock flows aren't implemented.

The root workspace is the canonical root. The public core contains reviewable Go validators, scanners, Schemas, synthetic fixtures, and product documentation. Private local management contains real device observations, tool state, runtime evidence, and credential references. Public export uses `governance/public-export-allowlist.txt` and `scripts/export-public.sh` as the explicit boundary. `tests/export-allowlist-test.sh` covers dry-run, poisoned allowlist, private-root rejection, and post-export publicscan. The release QA gate still runs the same EXP cases and records the receipt in private local management.

## What Works Now

The current implementation includes:

- `./scripts/doctor.sh`, `./scripts/doctor.sh --json`, `./scripts/doctor.sh --recommend`, and `./scripts/doctor.sh --json --recommend`. They read Linux host facts; `--recommend` adds deterministic assessment/recommendations from the same facts. They don't write machine state, install tools, or save real host data.
- A direct command surface that manages only the OpenCode CLI binary:

```text
go run ./cmd/omyaipc install [--version x.y.z]
go run ./cmd/omyaipc upgrade [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

Without `--version`, `install` and `upgrade` resolve the latest release through the official `anomalyco/opencode` GitHub Releases API. The optional `--version x.y.z` selects only that exact version. The lifecycle accepts one exact asset, `opencode-linux-x64.tar.gz`, whose release metadata must include a valid size and SHA-256 digest. It checks both values after download. The archive must contain exactly one regular executable named `opencode` at its root. Before activation, the staged binary runs `--version` in isolated directories and must report the exact resolved version.

All four commands require Linux amd64 with glibc and a non-root user. The safety gate stops when OpenCode Desktop is installed, when the current user has an active OpenCode or Desktop process, or when `$HOME/.local/bin/opencode` isn't the OMyAIPC-managed activation link.

The managed root is `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`, and the activation entry is `$HOME/.local/bin/opencode`. An upgrade keeps one previous binary. `rollback` swaps current and previous, with no longer version history. `uninstall` removes only the managed root and managed activation link. It preserves OpenCode's own configuration, data, state, and cache, and it has no purge mode.

The current implementation also includes:

- `cmd/schema-check`, which validates six `schema_version=1` document kinds: catalog, desired-manifest, observed-report, canonical-plan, install-receipt, and install-lock.
- `cmd/publicscan` and `internal/publicscan`, which check credentials, identity, IP addresses, absolute machine paths, raw logs, and forbidden directories.
- Synthetic fixtures, negative fixtures, and Go tests for data boundaries, Schema constraints, Doctor facts, and the OpenCode CLI lifecycle above.
- OpenCode as the first workspace manager for reading, bootstrap, and public checks. After bootstrap, Codex and Claude Code can also open the same canonical root, review documents, and run gates.

These four commands form a deliberately narrow OpenCode CLI binary manager, not the general OMyAIPC execution engine. Doctor remains read-only and never invokes them.

## How a Novice Starts

Use a Linux host for every step. Keep real machine data outside the public root.

1. Clone the repository and enter the canonical root.
2. Start with OpenCode. Read this README, the [Doctor contract](docs/doctor-contract.md), the [architecture](docs/architecture.md), and the [roadmap](docs/roadmap.md). OpenCode is the first prerequisite and bootstrap workspace manager in the OMyAIPC plan.
3. For the first bootstrap, you may use a free model that is currently available through OpenCode. Availability, cost, quota, region, and privacy terms belong to the third party. OMyAIPC never promises that a model is free, stable, or permanently available.
4. Run the public checks locally:

```text
go test ./...
go vet ./...
gofmt -l cmd internal
./scripts/doctor.sh
./scripts/doctor.sh --json
./scripts/doctor.sh --recommend
./scripts/doctor.sh --json --recommend
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/omyaipc-verify-kb.sh
```

5. To manage the OpenCode CLI binary, run the four `go run ./cmd/omyaipc ...` commands directly on a host that meets the platform and safety gates above. Omitting `--version` selects latest; providing it pins the exact version. Doctor doesn't generate or execute these operations.
6. After bootstrap, Codex or Claude Code may continue as a supported workspace manager for the same root. Today they can read, review, and run checks. They can't turn this narrow OpenCode CLI manager into an unimplemented general `plan`, `apply`, Desktop, other-tool, GUI, or Agent flow.

## What Doctor Reports

The complete contract is in [docs/doctor-contract.md](docs/doctor-contract.md). The current Doctor implements facts and collection status by default; `--recommend` adds deterministic assessment/recommendations from the same facts. User-approved plans are not implemented.

The `--json` output has these stable fields:

- System facts: operating system, architecture, distribution name, version, and kernel.
- CPU, memory, swap, storage, and GPU facts. Missing values become `unavailable`. No GPU is an empty array.
- Tool visibility: `present` or `absent` status for OpenCode, Codex, Claude, Paperclip, WorkBuddy, ULW, Pi, Ollama, ComfyUI, and Paseo commands.
- Base tools: Git and Go status and version text.
- Network collection status: reachability, offline reason, and whether a proxy is configured. Doctor doesn't record proxy values.
- Support status: Linux is `supported`; non-Linux is `unsupported` and ends with the stable unsupported status.
- `--recommend` additionally emits `assessment` and `recommendations` with the stable rule id `builtin-v1` and a fixed order. It does not execute writes.

Doctor doesn't turn facts into a plan, doesn't ask for or save credentials, and doesn't modify the host. `--recommend` only emits deterministic assessment/recommendations; user-approved plans remain future work. The four OpenCode CLI lifecycle commands are separate, explicit entry points, not Doctor's recommendation or plan layer.

## Model Recommendation Order

The management model order must be configurable. The requested recommendation is: preferred management model **GPT-5.6 Terra Fast or Kimi K3**, with **GLM-5.2** as the fallback. This is a configuration recommendation. It doesn't mean that the repository bundles access, free quota, or permanent availability.

The first bootstrap may use a free model currently available through OpenCode. A third party can change availability, cost, quota, region, and privacy terms at any time. The project makes no guarantee. Credentials stay in local tool configuration. Public examples use abstract placeholders only.

## What It Does Not Yet Do

- Outside the OpenCode CLI binary, it doesn't install, upgrade, roll back, uninstall, or configure other AI tools. It doesn't manage OpenCode Desktop.
- It doesn't provide the general `Schema -> approval -> receipts/install-lock` execution chain. The current CLI has no `plan`, `apply`, approval record, receipts, or execution journal.
- It doesn't provide general `verify` or data rollback. The current `rollback` swaps one previous OpenCode binary only. It doesn't roll back configuration, data, state, or cache.
- It doesn't provide purge, a background daemon, or unattended upgrades. A user must run each lifecycle command directly.
- Current operations try to keep or restore binary state on detected failure paths, but they don't guarantee transaction recovery after a process crash or power loss.
- It doesn't provide a standalone Linux GUI, an embedded Agent, or a separate installer. All three are future phases.
- It doesn't provide a cloud control plane, remote coordination, or cross-organization sync.
- It doesn't promise that a third-party model is free, available, compatible, or permanent.
- It doesn't support macOS or Windows, and it won't add cross-platform CI.

## Privacy, Public Export, and Rollback

The public core and private local management are two boundaries inside one canonical root. The public core contains only publicly reproducible source, Schemas, synthetic data, scanners, and reviewed documentation. Real observed reports, tool versions and paths, raw logs, sessions, credentials, proxy values, and rollback evidence stay in private local management and never enter a public export.

`governance/public-export-allowlist.txt` and `scripts/export-public.sh` are the current explicit export boundary. `tests/export-allowlist-test.sh` covers the four EXP cases. Release QA must run EXP-001 through EXP-004 again and record the receipt in private local management.

The current OMyAIPC `rollback` belongs only to the OpenCode CLI binary manager. It swaps current with the one previous binary inside the managed root. It isn't a Schema-driven plan rollback, and it doesn't roll back OpenCode configuration, data, state, or cache. The current CLI has no approval, receipts, install lock, or journal, and it offers no crash-transaction guarantee.

The general execution flow remains future work. It must pass Schema validation, receive user approval, write receipts for each step, complete verify, and roll back from the locked state in reverse dependency order when it fails. A documentation or export problem is rolled back by reverting the relevant change or export result. History isn't rewritten, and destructive reset isn't used.

Operational knowledge follows an append-only `logs/` rule. Reusable lessons move from logs to knowledge to a declarative proposal. Every proposal requires human review and signing. Autonomous code mutation is never allowed.

## Contribution

Read [PROJECT.md](PROJECT.md), [SECURITY.md](SECURITY.md), and [CONTRIBUTING.md](CONTRIBUTING.md) first. Use synthetic data, abstract paths, and reproducible public tests. Never submit credentials, identity data, real host facts, raw logs, or private directories.

Documentation changes have a docs-only TDD exemption because they have no production behavior delta. Contributors still need deterministic content assertions for required headings, current versus roadmap boundaries, Linux-only policy, model wording, and links. Run publicscan, knowledge-base checks, and the shared Go gates. Unimplemented behavior must be labeled roadmap work, never implied by prose.

### Community expectations

- **Test on a variety of Linux mini PCs.** Different distributions, kernels, GPUs, and disk layouts expose new compatibility edges. Run Doctor and the OpenCode CLI lifecycle on your own hardware, then bring reproducible environment details to an issue for discussion.
- **Report reproducible compatibility findings.** Speak in synthetic host snapshots, abstract paths, and negative fixtures so real host data stays out of the repository. Discuss first, then submit against the Schema and gates.
- **Contribute reviewed tool adapters or documentation.** New tool adapters use synthetic and negative fixtures to verify boundaries. Product documentation respects the Linux-only policy, keeps facts separate from roadmap, and requires reviewer sign-off.
- **Never submit credentials, real host data, or private directories.** Credentials stay in local tool configuration (mode 600). Observed reports, raw logs, IP addresses, absolute machine paths, and session content never enter the repository or any public export. See [SECURITY.md](SECURITY.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

## Roadmap

The roadmap is decision complete. Every phase has entry criteria, deliverables, exit criteria, and dependencies. The canonical root, public export, Doctor advice, and the minimal four-command OpenCode CLI lifecycle have implementations now. That completed lifecycle slice manages one tool's Linux x64 binary only. The shared multi-member Go engine for `check`, `discover`, `plan`, `apply`, `verify`, and receipt-and-lock-based `rollback` remains future work, followed by governed sedimentation, a standalone Linux GUI, an embedded Agent, and community release. See [docs/roadmap.md](docs/roadmap.md).

OMyAIPC is Linux only forever. It makes no promise about cross-platform releases, model access, cloud services, or unattended upgrades.
