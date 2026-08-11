---
name: omyaipc-maintenance
description: "MUST USE for natural-language requests to inspect, diagnose, install, upgrade, rollback, uninstall, configure, or maintain OMyAIPC or any registered AI tool in this project. This skill is the single workflow owned by the project root and adapts to OpenCode (canonical host), Claude Code, and Codex through thin portable adapters in .agents/skills/ and .claude/skills/. Always read the matching page in the references/ folder before acting; never invent hostnames, credentials, versions, receipts, or absolute paths; every state-changing step must show a preview and require explicit confirmation. The deterministic write surfaces are independent: cmd/installer first-installs a bundled clean public Mode B OMyAIPC workspace, while cmd/omyaipc manages the OpenCode CLI lifecycle. For other registered tools, defer to verified local runbooks and official-source guidance; never claim automation that does not exist. Triggers: 'OMyAIPC', 'omyaipc', 'omyaipc-maintenance', 'doctor', 'discover', 'inventory', 'member', 'catalog', 'manifest', 'observed-report', 'canonical-plan', 'onboarding', 'troubleshoot', 'install', 'uninstall', 'upgrade', 'rollback', 'configure', 'maintain', 'inspect', 'diagnose', '审核', '排障', '安装', '卸载', '升级', '运维', '维护', '知识库'."
---

# OMyAIPC Maintenance Playbook

The project directory plus this loaded skill is the primary product surface. The skill is the single owned workflow for natural-language management of the local AI tools registered in this repo. Everything else either adapts to this file (Claude Code, Codex) or hosts it (OpenCode). Keep one fact owner; link rather than copy.

## Hard rules (skip these and you redo the work)

1. **Never store credentials in this repo.** API keys, OAuth tokens, refresh tokens, SSH private keys, browser cookies, session files, and any "desensitized" rephrasings stay in the user's tool config (mode 600) or in an environment variable. Examples use `<redacted>`, `<placeholder>`, `env:<NAME>`, `keychain:<NAME>`, or `secret:<NAME>` only.
2. **Read the matching reference first.** The references/ folder is the workflow; this file is the entry point. The task-to-reference map is below.
3. **Local before external.** When present, inventory, member README, member knowledge, and a private logs/ are the local sources. A public clone does not contain them and never invents them; it relies on the per-member public `members/<id>/README.md` and the user's private evidence root outside the checkout. Only then reach for official sources on `official-sources.md` when that file is present, otherwise for the official-source links in each member README. Local scripts and the `cmd/omyaipc` binary are the deterministic execution layer in this repo.
4. **Preview, then confirm.** Every step that would change state on the user's machine must show a six-field preview (exact command, selector, managed targets, changes, rollback implications, preconditions — see `references/safety.md`). Wait for an explicit confirmation before applying. Confirmations are not reusable across sessions.
5. **Logs are append-only and private.** New entries go to the user's private evidence root, never inside the public repo. The agent **drafts** the five-section entry for the user to author and the user **promotes** reusable lessons into a `references/` page or `<member>/knowledge/`; the agent never writes `logs/` and never promotes on its own.
6. **Linux only.** macOS and Windows are out of scope. Both write surfaces require Linux amd64, glibc, and non-root execution. The workspace installer reuses existing OpenCode CLI and Go commands unchanged; when either is absent, it may bootstrap the latest official release for the current user after preview and confirmation. It never installs OpenCode Desktop and never replaces an existing command.

## What this repo actually does today

| Capability | Where it lives | Honest status |
|---|---|---|
| Read this repo, explain its parts | This skill | Available now |
| Validate any of the six `schema_version=1` documents | `go run ./cmd/schema-check <kind> <path>` | Available now; transient stdout only |
| Public-safety scan of the worktree and history | `go run ./cmd/publicscan [root]`, `scripts/scan-all-commit-trees.sh` | Available now; transient stdout only |
| Doctor facts and `--recommend` snapshot | `scripts/doctor.sh` | Available now |
| OpenCode CLI lifecycle (install, upgrade, rollback, uninstall) | `go run ./cmd/omyaipc ...` | Available now, Linux amd64, non-root, glibc only; six-field preview required |
| Bundled public Mode B workspace first install | `cmd/installer`, built by `scripts/build-installer.sh` | Available now; public-allowlist payload plus SHA-256 manifest, six-field preview and final modal confirmation |
| Bootstrap knowledge-base checks | `scripts/omyaipc-verify-kb.sh`, `scripts/qa-public-safety.sh` | Available now |
| Multi-member `plan`, `apply`, `verify`, journal-wide `rollback` | `docs/roadmap.md` | Not implemented |
| Standalone Linux GUI, embedded Agent, unattended upgrade | `docs/roadmap.md` | Not implemented |
| Free model endpoint or service-level guarantee | README, `docs/roadmap.md` | Out of scope |

If a user asks for multi-member execution, the Phase 5 management GUI, an embedded Agent, or unattended upgrade, point at `docs/roadmap.md` and stop. Never claim automation that does not exist.

## Adapter routing

- **OpenCode** loads `.opencode/skills/omyaipc-maintenance/SKILL.md` directly. It is the canonical host.
- **Codex** loads `.agents/skills/omyaipc-maintenance/SKILL.md`. That file is a thin pointer; the body tells the model to open the canonical path before answering.
- **Claude Code** loads `.claude/skills/omyaipc-maintenance/SKILL.md`. Same rule: thin pointer, open the canonical path before answering.

The two adapters carry identical frontmatter to the canonical file. Their bodies reference the canonical path only; they do not duplicate wording, do not carry `references/` links, and do not own content. Update the canonical skill first, then mirror the frontmatter into the adapters.

## Task to reference map

| Task | Read first |
|---|---|
| First time in a fresh clone, or wonder what the repo is | `references/onboarding.md` |
| Adopt, drop, or re-promote a member, or need to load real install/upgrade/rollback/uninstall semantics | `references/member-lifecycle.md` |
| Anything that touches credentials, paths, machine identity, or preview/confirmation | `references/safety.md` |
| Schema rejection, scanner finding, broken link, or adapter check | `references/troubleshooting.md` |
| Promote a `logs/` lesson into a typed reference, declarative proposal, or human review | `references/sedimentation.md` |

The matrix on the right is exhaustive. If you touch a workflow, the answer is in one of these five pages.

## Five-stage loop for any state-changing action

Every action against this repo or the user's machine follows the same loop:

1. **Observe** — identify the workspace state (Mode A private canonical, Mode B public clone, or Mode C incomplete/mixed; see `references/onboarding.md`), then read the matching reference and the member's local README/knowledge when they exist; on Mode B, use `members/<id>/README.md` and the user's private evidence root. When present, `inventory.md` is the version/path/port fact source. In Mode C, stop and ask the user which mode they intend.
2. **Plan** — describe the change in plain language and show the exact command, JSON, or document it would produce.
3. **Preview** — show the six fields from `references/safety.md`: exact action, selector, managed targets, changes, rollback implications, and preconditions. For workspace install the selector is `bundled payload`, with no version field or release digest. For `cmd/omyaipc`, the selector is only an explicit `--version x.y.z` or literal `latest`; its release values and stdout outcomes belong only to the independent OpenCode CLI lifecycle. For JSON changes, run `go run ./cmd/schema-check <kind> <staging copy>` on a copy in `/tmp/`, not the live private root.
4. **Confirm** — wait for an explicit, attributable yes for everything that writes outside the repo. Anything ambiguous ("sure", "ok", "go ahead") is not enough. Confirmations are not reusable across sessions.
5. **Record** — when the action finishes, the agent **drafts** a five-section entry for the user's `logs/` (symptom, investigation, operation, verification, sedimentation); the user **authors** the entry into the private evidence root and the user **promotes** reusable lessons per `references/sedimentation.md`. The agent does not write `logs/` and does not promote lessons. The verification section references the transient stdout line as the **emitted success evidence** and notes that stdout is plain evidence — it stays plain evidence and is never transformed by hand into a structured `install-receipt.json`, `install-lock.json`, or canonical-plan. Never edit a `logs/` entry after the fact.

## Honesty checks before you finish

- Did a skill-definition change duplicate workflow rules outside the canonical skill or its thin adapters? Remove the duplicate and keep the fact owner here. Operational changes still go to their declared owner files.
- Does your change introduce a real hostname, username, IP, or absolute path? Replace with a placeholder.
- Does your change add an inline shell field to a JSON document? Schema decoding rejects it; do not write it.
- Did `go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance` (the correct command form for the public-safety scanner) return zero findings, and do the cross-link check and the structural tests in `internal/skillcheck` pass? If not, fix before declaring done.
- Did you say `cmd/installer` upgrades, rolls back, uninstalls, configures, replaces, or installs OpenCode Desktop? Reword it: the installer only bootstraps the CLI when no OpenCode command exists, otherwise it reuses the existing command unchanged.
- Did you invent workspace overwrite, upgrade, uninstall, a version, a receipt, or remote release behavior? None exists today.
- Did you treat a transient stdout line as a structured on-disk receipt? `cmd/omyaipc` writes nothing on success besides the stdout line; `cmd/schema-check` and `cmd/publicscan` do not store findings. Stdout is the **emitted success evidence** of a successful lifecycle; the user (or any agent) does not transform it into `install-receipt.json` / `install-lock.json` / canonical-plan by hand.
- Did you describe self-upgrade of the opencode member as something that happens inside the running OpenCode session? It doesn't — the active-process safety gate refuses it, and the skill must walk through the exit-and-terminal handoff from `references/safety.md`.
- Did you point credential or security work at a `security/` directory in the repo? There is no such directory in the public root; route to `SECURITY.md` and the user's private evidence root, never to an invented path.
