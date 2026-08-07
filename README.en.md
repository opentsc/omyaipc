# OMyAIPC, English README

> OMyAIPC is a local tool workspace for Linux AI mini PCs. The current version provides read-only Doctor facts and, under `--recommend`, deterministic assessment/recommendations, plus public safety scanning, strict Schema validation, and synthetic fixtures. Installation, plans, execution, a GUI, and an Agent remain roadmap work.

**The platform boundary is fixed: Linux only forever.** OMyAIPC will never support macOS or Windows, and it will not add cross-platform CI. The Chinese README is the primary entry point. This is the full English README. See [`README.md`](README.md).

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

OMyAIPC is a local Linux workspace and management contract for AI tools. It separates desired state, machine facts, deterministic plans, and execution evidence into reviewable data shapes. The long-term goal is a tool manager with a clear privacy boundary, explicit user approval, verifiable receipts, and rollback records.

The root workspace is the canonical root. The public core contains reviewable Go validators, scanners, Schemas, synthetic fixtures, and product documentation. Private local management contains real device observations, tool state, runtime evidence, and credential references. Public export uses `governance/public-export-allowlist.txt` and `scripts/export-public.sh` as the explicit boundary. `tests/export-allowlist-test.sh` covers dry-run, poisoned allowlist, private-root rejection, and post-export publicscan. The release QA gate still runs the same EXP cases and records the receipt in private local management.

## What Works Now

The current implementation includes:

- `./scripts/doctor.sh`, `./scripts/doctor.sh --json`, `./scripts/doctor.sh --recommend`, and `./scripts/doctor.sh --json --recommend`. They read Linux host facts; `--recommend` adds deterministic assessment/recommendations from the same facts. They don't write machine state, install tools, or save real host data.
- `cmd/schema-check`, which validates six `schema_version=1` document kinds: catalog, desired-manifest, observed-report, canonical-plan, install-receipt, and install-lock.
- `cmd/publicscan` and `internal/publicscan`, which check credentials, identity, IP addresses, absolute machine paths, raw logs, and forbidden directories.
- Synthetic fixtures, negative fixtures, and Go tests for data boundaries, Schema constraints, and Doctor facts.
- OpenCode as the first workspace manager for reading, bootstrap, and public checks. After bootstrap, Codex and Claude Code can also open the same canonical root, review documents, and run gates.

There is no OMyAIPC engine that installs, upgrades, uninstalls, or configures tools in the current version. The workspace manager role of OpenCode, Codex, and Claude Code does not let them bypass Schemas or replace the future Go engine.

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

5. After bootstrap, Codex or Claude Code may continue as a supported workspace manager for the same root. Today they can read, review, and run checks. They cannot run an OMyAIPC install, apply, upgrade, uninstall, GUI, or Agent flow that has not been implemented.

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

Doctor doesn't turn facts into a plan, doesn't ask for or save credentials, and doesn't modify the host. `--recommend` only emits deterministic assessment/recommendations; user-approved plans remain future work.

## Model Recommendation Order

The management model order must be configurable. The requested recommendation is: preferred management model **GPT-5.6 Terra Fast or Kimi K3**, with **GLM-5.2** as the fallback. This is a configuration recommendation. It doesn't mean that the repository bundles access, free quota, or permanent availability.

The first bootstrap may use a free model currently available through OpenCode. A third party can change availability, cost, quota, region, and privacy terms at any time. The project makes no guarantee. Credentials stay in local tool configuration. Public examples use abstract placeholders only.

## What It Does Not Yet Do

- It doesn't install, upgrade, uninstall, or configure AI tools.
- It doesn't execute `apply`, `verify`, or `rollback`, and it has no unattended upgrades.
- It doesn't provide user-approved plan generation.
- It doesn't provide a standalone Linux GUI, an embedded Agent, or a separate installer. All three are future phases.
- It doesn't provide a cloud control plane, remote coordination, cross-organization sync, or a background daemon.
- It doesn't promise that a third-party model is free, available, compatible, or permanent.
- It doesn't support macOS or Windows, and it will not add cross-platform CI.

## Privacy, Public Export, and Rollback

The public core and private local management are two boundaries inside one canonical root. The public core contains only publicly reproducible source, Schemas, synthetic data, scanners, and reviewed documentation. Real observed reports, tool versions and paths, raw logs, sessions, credentials, proxy values, and rollback evidence stay in private local management and never enter a public export.

`governance/public-export-allowlist.txt` and `scripts/export-public.sh` are the current explicit export boundary. `tests/export-allowlist-test.sh` covers the four EXP cases. Release QA must run EXP-001 through EXP-004 again and record the receipt in private local management.

There is no executable change path today, so there is no usable OMyAIPC rollback yet. Future execution must pass Schema validation, receive user approval, write receipts for each step, complete verify, and roll back from the locked state in reverse dependency order when it fails. A documentation or export problem is rolled back by reverting the relevant change or export result. History is not rewritten, and destructive reset is not used.

Operational knowledge follows an append-only `logs/` rule. Reusable lessons move from logs to knowledge to a declarative proposal. Every proposal requires human review and signing. Autonomous code mutation is never allowed.

## Contribution

Read [PROJECT.md](PROJECT.md), [SECURITY.md](SECURITY.md), and [CONTRIBUTING.md](CONTRIBUTING.md) first. Use synthetic data, abstract paths, and reproducible public tests. Never submit credentials, identity data, real host facts, raw logs, or private directories.

Documentation changes have a docs-only TDD exemption because they have no production behavior delta. Contributors still need deterministic content assertions for required headings, current versus roadmap boundaries, Linux-only policy, model wording, and links. Run publicscan, knowledge-base checks, and the shared Go gates. Unimplemented behavior must be labeled roadmap work, never implied by prose.

## Roadmap

The roadmap is decision complete. Every phase has entry criteria, deliverables, exit criteria, and dependencies. It first stabilizes the canonical root and public export, then adds deterministic Doctor assessment/recommendations, the OpenCode-first lifecycle, and one Go engine for check, discover, plan, apply, verify, and rollback. Governed sedimentation, a standalone Linux GUI, an embedded Agent, and community release come later. See [docs/roadmap.md](docs/roadmap.md).

OMyAIPC is Linux only forever. It makes no promise about cross-platform releases, model access, cloud services, or unattended upgrades.
