# OMyAIPC, English README

> `cmd/installer` can first-install OMyAIPC as a clean, complete public Mode B workspace. It reuses existing OpenCode CLI and Go commands unchanged, or bootstraps a missing command for the current user from verified official release metadata. It never installs OpenCode Desktop. Alternatively, clone the project and open it in OpenCode, then ask in English (or Chinese) to inspect the environment, upgrade OpenCode, troubleshoot Codex, or onboard a registered member. OpenCode loads `.opencode/skills/omyaipc-maintenance/SKILL.md`; Claude Code and Codex reach the same skill through thin adapters in the public export. The four separate `cmd/omyaipc` commands manage later OpenCode CLI lifecycle operations. There is no general multi-member executor, Phase 5 management GUI, daemon, or autonomous self-evolution.

**The platform boundary is fixed: Linux only forever.** OMyAIPC will never support macOS or Windows, and it will not add cross-platform CI. The Chinese README is the primary entry point. This is the full English README. See [`README.md`](README.md).

## What It Is

OMyAIPC is a Linux local workspace whose single product surface is "open the project root in your editor and let the AI assistant manage your registered local AI tools in natural language."

- **User-facing layer**: natural language. Clone → open the project root in OpenCode → ask in natural language → skill routes → preview → user confirms → execute → verify → sediment.
- **Skill and adapter layer**: the canonical playbook lives at `.opencode/skills/omyaipc-maintenance/SKILL.md` and is loaded directly by OpenCode. Claude Code reaches it through `CLAUDE.md` plus `.claude/skills/omyaipc-maintenance/SKILL.md`. Codex reaches it through `AGENTS.md` plus `.agents/skills/omyaipc-maintenance/SKILL.md`. The three frontmatter blocks match verbatim; the two adapter bodies only point at the canonical path and never duplicate content.
- **Deterministic execution layer**: `scripts/` (Doctor, verify-kb, qa-public-safety, scan-all-commit-trees, export-public, and so on) and `cmd/omyaipc` (the four-command OpenCode CLI binary lifecycle).
- **Data classification layer**: the in-repo `governance/public-export-allowlist.txt` and `scripts/export-public.sh` separate the public core from private local management. `go run ./cmd/publicscan [root]` and `go run ./cmd/schema-check <kind> <path>` are the public-safety gates.

Natural-language matching is mediated by the model. Where the host supports an explicit named-skill selection (OpenCode's `/omyaipc-maintenance` or the skill name), that selection is a deterministic fallback that bypasses the model's routing decision.

## How the Three Hosts Reach the Same Skill

| Host | Loading path | Role |
|---|---|---|
| OpenCode | `.opencode/skills/omyaipc-maintenance/SKILL.md` | Canonical host, loading the canonical playbook directly |
| Claude Code | `CLAUDE.md` (which does `@AGENTS.md`) + `.claude/skills/omyaipc-maintenance/SKILL.md` | Thin adapter: imports AGENTS.md, then a thin pointer at the canonical path |
| Codex | `AGENTS.md` + `.agents/skills/omyaipc-maintenance/SKILL.md` | Thin adapter: thin pointer at the canonical path |

Edit order: change the canonical file first, then mirror the `name` and `description` lines into both adapters. Adapter bodies stay as a pointer to the canonical path, never copy content, and never carry `references/` links.

## Why OMyAIPC

Running an AI toolchain across multiple Linux AI mini PCs usually means a pile of ad-hoc shell commands, configuration scattered across home directories, and critical facts living only in the operator's head. It's hard to reproduce, and there's nothing to roll back to. OMyAIPC narrows that surface on purpose:

- **Real host facts stay local.** Architecture, distribution, disk, GPU, and tool visibility are read on the host only. Nothing is uploaded, nothing is committed. Public export allows synthetic data, abstract paths, and reviewed product docs.
- **Every write requires explicit confirmation, never a silent change.** The Phase 2 installer writes the OMyAIPC workspace only after a six-field preview, preview confirmation, and a final modal confirmation. Each of the four independent `cmd/omyaipc` OpenCode lifecycle commands has its own preview and confirmation. There is no background daemon or unattended upgrade.
- **State is verifiable and reversible.** Downloads check size and SHA-256. Archives must contain exactly one `opencode` executable. The staged binary reports its exact version in isolated directories before activation. `rollback` swaps current with the one previous binary.
- **The boundary is written down, not implied.** The roadmap lists what's not yet implemented. OMyAIPC doesn't quietly grow into a general execution engine, GUI, daemon, MCP service, or autonomous self-evolving system.

## Quick Links

- Product scope and governance: [PROJECT.md](PROJECT.md)
- Architecture and public/private boundaries: [docs/architecture.md](docs/architecture.md)
- Detailed roadmap: [docs/roadmap.md](docs/roadmap.md)
- Doctor contract: [docs/doctor-contract.md](docs/doctor-contract.md)
- Linux installer contract: [docs/installer-contract.md](docs/installer-contract.md)
- Merge provenance: [docs/provenance.md](docs/provenance.md)
- Contributions: [CONTRIBUTING.md](CONTRIBUTING.md)
- Data classification: [DATA-CLASSIFICATION.md](DATA-CLASSIFICATION.md)
- Security policy: [SECURITY.md](SECURITY.md)
- Canonical skill: [.opencode/skills/omyaipc-maintenance/SKILL.md](.opencode/skills/omyaipc-maintenance/SKILL.md)
- Claude Code adapter: [.claude/skills/omyaipc-maintenance/SKILL.md](.claude/skills/omyaipc-maintenance/SKILL.md) (thin pointer; part of the public export)
- Codex adapter: [.agents/skills/omyaipc-maintenance/SKILL.md](.agents/skills/omyaipc-maintenance/SKILL.md) (thin pointer; part of the public export)

## What Works Now

The current implementation includes:

- **The canonical skill and three-host adapters**: `.opencode/skills/omyaipc-maintenance/SKILL.md` carries the playbook directly. `references/onboarding.md`, `references/member-lifecycle.md`, `references/safety.md`, `references/troubleshooting.md`, and `references/sedimentation.md` are the skill's sub-pages. `.claude/skills/` and `.agents/skills/` each hold one thin pointer; both adapters ship with the public export. `internal/skillcheck` runs structural assertions that keep the frontmatter in sync, prevent `references/` from being copied into the adapters, and confirm that `CLAUDE.md` imports `AGENTS.md`. `go test ./...` runs Go tests across `cmd/` and `internal/` only; it proves the structural contract, never the live safety gate or the public export.
- **`scripts/doctor.sh`** with `--json`, `--recommend`, and `--json --recommend`. Doctor reads Linux host facts only; `--recommend` adds deterministic assessment/recommendations from the same facts. It doesn't write machine state, install tools, or save real host data.
- **The `cmd/installer` OMyAIPC workspace installer**: it verifies a bundled payload from the public export allowlist and SHA-256 manifest, then first-installs a clean, complete Mode B workspace. The default target is `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace`; the user may choose an existing parent directory, in which case the installer creates an `OMyAIPC` child without overwrite. The resolved path appears in the six-field preview and is bound with the payload fingerprint to the one-use confirmation token; changing directories invalidates the old preview. It creates `$HOME/.local/bin/omyaipc`, which executes `opencode <workspace>`, plus an XDG desktop entry. It requires Linux amd64, glibc, and non-root execution. Existing OpenCode CLI and Go commands are reused unchanged; missing commands are downloaded from official release metadata, checked by size and SHA-256, and installed only for the current user. OpenCode Desktop is not installed. There is no version field and the workspace selector is `bundled payload`. The preview is followed by a final modal confirmation. The workspace path is first-install only, refuses an existing target, and has no overwrite, workspace upgrade, or workspace uninstall behavior. Private files never ship.
- **`cmd/omyaipc`** and `internal/opencode` provide a direct command surface that manages only the OpenCode CLI binary. The skill calls these after a preview-and-confirm loop; they're not commands the user is expected to memorise. Four subcommands, each independently:

```text
go run ./cmd/omyaipc install   [--version x.y.z]
go run ./cmd/omyaipc upgrade   [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

The preview is six fixed fields (exact command, selector, managed targets, changes, rollback implications, preconditions) shown by the skill before any call. Without `--version`, `install` and `upgrade` resolve the latest release through the official `anomalyco/opencode` GitHub Releases API; the resolution happens **at execution time**, not at preview time. The optional `--version x.y.z` selects only that exact version. The lifecycle accepts one exact asset, `opencode-linux-x64.tar.gz`, whose release metadata must include a valid size and SHA-256 digest. It checks both values after download. The archive must contain exactly one regular executable named `opencode` at its root. Before activation, the staged binary runs `--version` in isolated directories and must report the exact resolved version.

The `latest` version, the exact version chosen when `--version` is omitted, and the upstream SHA-256 digest are all resolved and verified against the live release metadata at execution time. The binary prints them on stdout as the **emitted success evidence**: `installed <v> sha256:<64hex>`, `upgraded <v> sha256:<64hex>`, `rolled back to <v>`, `uninstalled` (rollback and uninstall do not re-fetch an asset, so no digest is reported; uninstall also reports no version). The skill relays that stdout line back to the user verbatim. Stdout is plain evidence and stays plain evidence; the user does not transform it into a structured `install-receipt.json`, `install-lock.json`, or execution journal by hand. `cmd/omyaipc` writes no structured `install-receipt.json`, no `install-lock.json`, and no execution journal today; those JSON artefacts are a Phase 3 Go-engine target that is not current. The preview never pre-resolves `latest` to a real version and never displays a digest — it shows only the user's explicit `--version x.y.z` (or the literal `latest` placeholder) and resolution happens at execution. The four subcommands — `install`, `upgrade`, `rollback`, `uninstall` — are listed separately and never compressed into a single composite verb in the docs. `install` rejects residual `current` / `previous` / `state` / `activation` as `ErrSafety`; the recovery path is `go run ./cmd/omyaipc uninstall` (which clears the whole managed root) or finishing a pending `upgrade` / `rollback`.

All four commands require Linux amd64 with glibc, a non-root user, no installed OpenCode Desktop at `/opt/OpenCode/ai.opencode.desktop`, no active same-UID OpenCode or Desktop process, and `$HOME/.local/bin/opencode` either absent or the OMyAIPC-managed activation symlink pointing at the managed `current`. When the gate refuses, the binary is refused; the skill does not uninstall Desktop for the user and does not relink `$HOME/.local/bin/opencode`. **OpenCode self-upgrade requires exiting the running session and switching to a fresh terminal**; the handoff is documented in `.opencode/skills/omyaipc-maintenance/references/safety.md`.

The managed root is `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`, and the activation entry is `$HOME/.local/bin/opencode`. An upgrade keeps one previous binary. `rollback` swaps current and previous, with no longer version history. `uninstall` removes only the managed root and managed activation link. It preserves OpenCode's own configuration, data, state, and cache, and it has no purge mode.

The current implementation also includes:

- `go run ./cmd/schema-check <kind> <path>`, which validates six `schema_version=1` documents: `catalog.json`, `desired-manifest.json`, `observed-report.json`, `canonical-plan.json`, `install-receipt.json`, and `install-lock.json`. The CLI accepts the short kinds `catalog`, `manifest`, `observed`, `plan`, `receipt`, and `lock`; anything else is rejected as `unknown schema kind`. The output is transient stdout (`valid schema=<kind> path=<path>`); no structured on-disk receipt is written.
- `go run ./cmd/publicscan [root]` and `internal/publicscan`, which check credentials, identity, IP addresses, absolute machine paths, raw logs, and forbidden directories. Transient stdout, no on-disk artefact.
- `scripts/omyaipc-verify-kb.sh`, `scripts/qa-public-safety.sh`, `scripts/scan-all-commit-trees.sh`, `scripts/export-public.sh`, and `tests/export-allowlist-test.sh`. The last one is the public-export test suite; refer to it as "the entire EXP test suite" and never as a brittle range. The case count grows as new regressions land.
- Synthetic fixtures, negative fixtures, and Go tests for data boundaries, Schema constraints, Doctor facts, the OpenCode CLI lifecycle above, and the skill and adapter structural contract.

These four `cmd/omyaipc` commands form a deliberately narrow OpenCode CLI binary manager, not the general OMyAIPC execution engine. Doctor remains read-only and never invokes them. There is no `security/` directory in the public root; credentials and security questions route to [`SECURITY.md`](SECURITY.md) and the user's private evidence root, never to an invented `security/` path.

## How a Novice Starts (the natural-language flow)

Use a Linux host for every step. The skill first decides which of three workspace states you are in, then chooses what to read and which gates to run:

- **Mode A — Private canonical workspace.** Both canonical-private markers are present on this checkout: `inventory.md` AND `.opencode/skills/aitools-maintenance/`. Per-member `README.md`, `<member>/knowledge/`, and `logs/` are expected. The private `aitools-maintenance` playbook also applies; private evidence lives under this checkout's `logs/` and per-member `knowledge/`.
- **Mode B — Public clone.** Neither canonical-private marker is present and the checkout has no private residue: no `logs/`, `.omo/`, `.evidence/`, `private-state/`, private member knowledge, private `.opencode` siblings, `backups`/`runtime`, or private top-level member trees. Ordinary `.git/` repository metadata may exist, but it is never exported. The skill must not invent missing private state. Per-member public facts come from `members/<id>/README.md`; private evidence lives outside the checkout at `<placeholder>/evidence/...`.
- **Mode C — Incomplete or mixed.** The workspace has only one of the canonical-private markers, has neither but with private residue, or is partial in any other way. The skill stops, asks which mode you intend, and only runs read-only gates (`go test ./...`, `go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance`, `./scripts/doctor.sh --json`) until you confirm. `scripts/omyaipc-verify-kb.sh` itself raises an "incomplete private root" or "unknown project root" error when its own mode check disagrees.

You clone, ask, see the preview, and confirm.

1. **Clone and enter the project root**

   ```text
   git clone <repo-url> omyaipc
   cd omyaipc
   ```

2. **Open the project root in OpenCode**. OpenCode scans `.opencode/skills/` at startup and loads the canonical skill automatically. If OpenCode is already running, quit and restart so the new skill is picked up.
3. **Ask in natural language**. The model routes the request into the canonical playbook based on the trigger keywords in the skill description. The four examples below cover the most common entry points:

   - **Check my AI tool environment**: "Run Doctor and show me the AI tool status on this host."
   - **Upgrade OpenCode**: "Upgrade OpenCode to latest." (Or pin a version: "Upgrade OpenCode to 1.2.3.") Note: OpenCode self-upgrade requires exiting the running OpenCode session and switching to a fresh terminal; the skill walks through the handoff.
   - **Troubleshoot Codex**: "Codex fails to start. Walk the runbook."
   - **Onboard one of the registered members**: "I want to onboard one of the registered AI tools. Give me the onboarding steps."

4. **Skill routes to facts available in the current workspace form**. Mode A reads `inventory.md`, `<member>/README.md`, `<member>/knowledge/`, and `logs/` in addition to the canonical skill and `references/`. Mode B reads `members/<id>/README.md`, the matching `references/<topic>.md`, and the user's private evidence root outside the checkout. Mode C stops and asks. It then proposes a plan and the matching `scripts/` call or `go run ./cmd/omyaipc ...` command.
5. **Preview (six fields), then explicit confirmation**. Anything that changes host state comes back as a preview first: exact command, selector (only an explicit `--version x.y.z` chosen by the user, or the literal `latest` placeholder that is explicitly marked as resolved at execution), managed targets (managed root, activation link, previous slot, state.json), changes (create/move/swap/delete), rollback implications, and preconditions (Linux amd64, glibc, non-root, no Desktop, no active process, managed activation link). The preview never names a resolved version or digest. The skill waits for an in-session "execute as previewed" before doing the write. Vague replies ("sure", "ok", "go ahead") do not count; sign-offs are not reusable across sessions.
6. **Execute and verify**. The skill calls the corresponding script or `cmd/omyaipc`. The binary prints the execution-time resolved version and digest on a single stdout line (`installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`); the skill relays that line. Verify with the shared gates (`scripts/doctor.sh`, `go test ./...`, `go run ./cmd/schema-check catalog fixtures/schema/catalog.json`, `go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance`, and so on).
7. **Sediment**. Promote reusable lessons through `logs -> knowledge -> declarative proposal`. Every proposal requires human review and signing. The skill never mutates code autonomously. A signed proposal is not a license to run `cmd/omyaipc` automatically; applying it still needs a fresh in-session confirmation. Sedimentation is **manual and human-reviewed** today; the future governed self-evolution path is on the roadmap.

### The three hosts all run this flow

- **OpenCode**: canonical host, loads `.opencode/skills/omyaipc-maintenance/SKILL.md` directly. Natural-language trigger matching is decided by the model; `/omyaipc-maintenance` is the deterministic fallback.
- **Claude Code**: `CLAUDE.md` does `@AGENTS.md` first, then hands off to `.claude/skills/omyaipc-maintenance/SKILL.md` (a thin pointer). Claude Code opens the canonical file before answering.
- **Codex**: `AGENTS.md` plus `.agents/skills/omyaipc-maintenance/SKILL.md` (a thin pointer). Same rule.

Edit the canonical file first, then mirror `name` and `description` back into both adapters. Adapter bodies stay as a pure pointer.

### Public gates you can run by hand

```text
go test ./...
go vet ./...
gofmt -l cmd internal
./scripts/doctor.sh
./scripts/doctor.sh --json
./scripts/doctor.sh --recommend
./scripts/doctor.sh --json --recommend
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
./scripts/omyaipc-verify-kb.sh
go run ./cmd/schema-check <kind> <path>
go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance
```

The skill calls these when it needs them; you can also run them by hand to verify any time.

`go test ./...` runs the Go test suite across `cmd/` and `internal/`. It covers the structural contract (skill/adapter shape, schema decoder, scanner, OpenCode CLI lifecycle code); it does NOT replace `cmd/publicscan` over real content, the live safety gate in `cmd/omyaipc`, or the public-export test suite. `schema-check` and `publicscan` exit non-zero on any rule violation; their stdout is transient, not stored as a structured receipt.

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

- The skill will not install, upgrade, roll back, uninstall, or configure AI tools other than the OpenCode CLI on your behalf. It doesn't manage OpenCode Desktop either. For any other member it routes the task to the member's README/knowledge and the official source, and asks you to run the upstream steps yourself.
- There is no general `Schema -> approval -> receipts/install-lock` execution chain. The current CLI has no `plan`, `apply`, approval record, receipts, or execution journal. The skill's preview-and-confirm loop only covers the narrow OpenCode CLI lifecycle.
- It doesn't provide general `verify` or data rollback. The current `rollback` swaps one previous OpenCode binary only. It doesn't roll back configuration, data, state, or cache.
- It doesn't provide purge, a background daemon, or unattended upgrades. A user must run each lifecycle command directly.
- Current operations try to keep or restore binary state on detected failure paths, but they don't guarantee transaction recovery after a process crash or power loss.
- The current installer implements only first installation of the bundled OMyAIPC Mode B workspace. It does not overwrite, upgrade, or uninstall that workspace. The four `cmd/omyaipc` commands independently manage the OpenCode CLI and are not follow-up workspace-installer actions. The standalone Linux management GUI, embedded Agent, MCP service, and autonomously evolving Agent remain future work. See [docs/roadmap.md](docs/roadmap.md).
- It doesn't provide a cloud control plane, remote coordination, or cross-organization sync.
- It doesn't promise that a third-party model is free, available, compatible, or permanent.
- It doesn't support macOS or Windows, and it won't add cross-platform CI.
- It doesn't provide a `security/` directory. The public repo doesn't carry one; credentials and security questions route to [`SECURITY.md`](SECURITY.md).

## Privacy, Public Export, and Rollback

The public core and private local management are two boundaries inside one canonical root. The public core contains only publicly reproducible source, Schemas, synthetic data, scanners, and reviewed documentation. Real observed reports, tool versions and paths, raw logs, sessions, credentials, proxy values, and rollback evidence stay in private local management and never enter a public export.

`governance/public-export-allowlist.txt` and `scripts/export-public.sh` are the current explicit export boundary. `tests/export-allowlist-test.sh` is the public-export test suite; refer to it as "the entire EXP test suite", never as a brittle range, because new regression cases land without renaming. Release QA must rerun the entire suite. The test suite's transient stdout is plain evidence; the user may keep their own copy of that stdout in their private evidence root, but it remains a plain line, not a structured `install-receipt.json` or `install-lock.json`. No script or agent transforms the export stdout into a structured receipt or lock today; structured artefacts land only with the Phase 3 Go engine, which is not implemented.

The current OMyAIPC `rollback` belongs only to the OpenCode CLI binary manager. It swaps current with the one previous binary inside the managed root. It isn't a Schema-driven plan rollback, and it doesn't roll back OpenCode configuration, data, state, or cache. The current CLI has no approval, receipts, install lock, or journal, and it offers no crash-transaction guarantee.

The general execution flow remains future work. It must pass Schema validation, receive user approval, write receipts for each step, complete verify, and roll back from the locked state in reverse dependency order when it fails. A documentation or export problem is rolled back by reverting the relevant change or export result. History isn't rewritten, and destructive reset isn't used.

Operational knowledge follows an append-only `logs/` rule. Reusable lessons move from logs to knowledge to a declarative proposal. Every proposal requires human review and signing. Autonomous code mutation is never allowed; the human signs and the human edits. Sedimentation is currently **manual and human-reviewed**: the agent writes no source code, no skill content, no JSON document, and no script in response to a `logs/` entry. A signed proposal approves the rule change, but every new session and every new implementation step still needs a fresh six-field preview and an explicit same-session confirmation before any executable write.

## Contribution

Read [PROJECT.md](PROJECT.md), [SECURITY.md](SECURITY.md), and [CONTRIBUTING.md](CONTRIBUTING.md) first. Use synthetic data, abstract paths, and reproducible public tests. Never submit credentials, identity data, real host facts, raw logs, or private directories.

Documentation changes have a docs-only TDD exemption because they have no production behavior delta. Contributors still need deterministic content assertions for required headings, current versus roadmap boundaries, Linux-only policy, model wording, and links. Run publicscan, knowledge-base checks, and the shared Go gates. Unimplemented behavior must be labeled roadmap work, never implied by prose.

### Community expectations

- **Test on a variety of Linux mini PCs.** Different distributions, kernels, GPUs, and disk layouts expose new compatibility edges. Run Doctor and the OpenCode CLI lifecycle on your own hardware, then bring reproducible environment details to an issue for discussion.
- **Report reproducible compatibility findings.** Speak in synthetic host snapshots, abstract paths, and negative fixtures so real host data stays out of the repository. Discuss first, then submit against the Schema and gates.
- **Contribute reviewed tool adapters or documentation.** New tool adapters use synthetic and negative fixtures to verify boundaries. Product documentation respects the Linux-only policy, keeps facts separate from roadmap, and requires reviewer sign-off.
- **Never submit credentials, real host data, or private directories.** Credentials stay in local tool configuration (mode 600). Observed reports, raw logs, IP addresses, absolute machine paths, and session content never enter the repository or any public export. See [SECURITY.md](SECURITY.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

## Roadmap

The roadmap is decision complete. Every phase has entry criteria, deliverables, exit criteria, and dependencies. See [docs/roadmap.md](docs/roadmap.md).

The canonical root, public export, Doctor advice, the independent OpenCode CLI four-command lifecycle slice, the Phase 2 bundled Mode B workspace installer, and the project-as-skill natural-language entry point plus the three-host adapters have implementations now. The shared multi-member Go engine for `check`, `discover`, `plan`, `apply`, `verify`, and receipt-and-lock-based `rollback`, followed by governed sedimentation, a standalone Linux management GUI, an embedded Agent, an MCP service, and community release, remain future work.

OMyAIPC is Linux only forever. It makes no promise about cross-platform releases, model access, cloud services, or unattended upgrades.
