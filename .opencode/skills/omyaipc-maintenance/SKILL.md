---
name: omyaipc-maintenance
description: "MUST USE for OMyAIPC knowledge-base work in a cloned checkout — guide a new user through read-only doctor/discovery, local inventory creation, member adoption, official-source-first installation guidance, validation, logs→knowledge learning, and uninstall boundaries. This skill never stores credentials and every destructive action requires an explicit preview and confirmation. The Go engine in this repo currently exposes schema validation and public-scanning only; install, apply, verify, and rollback are documented as roadmap in docs/roadmap.md and are NOT implemented yet. The HOW lives in references/ — read the matching one BEFORE acting. Triggers: 'OMyAIPC', 'omyaipc', 'omyaipc-maintenance', 'doctor', 'discover', 'inventory', 'member', 'catalog', 'manifest', 'observed-report', 'canonical-plan', 'onboarding', 'troubleshoot', 'install', 'uninstall', 'upgrade', 'install', '审核', '排障', '安装', '卸载', '升级', '运维', '维护', '知识库'."
---

# OMyAIPC Maintenance Playbook

This skill guides a cloned user through the safe, read-only parts of OMyAIPC. The repo today ships documentation, JSON Schema contracts, and a public-safety scanner. It does not ship an installer. The skill name in frontmatter must match the directory name; if you rename one, rename the other.

## Hard rules (skip these and you redo the work)

1. **Never store credentials in this repo.** API keys, tokens, passwords, cookies, OAuth responses, and SSH keys stay in the tool's own config (mode 600) or in an environment variable. Examples in this repo use `<redacted>`, `<placeholder>`, `env:<NAME>`, `keychain:<NAME>`, or `secret:<NAME>` references only.
2. **Read first, then act.** Follow the `references/` map below. Do not invent commands from memory; the README and `docs/architecture.md` define the data flow.
3. **Local before external.** Check the local docs, fixtures, and `scripts/` before reaching for upstream sources. The repo already proves every asserted behavior with `go test ./...` against synthetic fixtures.
4. **Preview, then confirm.** Every step that would change state on the user's machine must show a dry-run or plan output first. Wait for explicit confirmation before applying.
5. **Logs are append-only.** New entries go to a private evidence root (never inside the public repo). When you learn something reusable, promote it to a `references/` page, not to `logs/`.

## Scope, honestly stated

| Capability | Status in this iteration |
|---|---|
| Read this repo and explain its parts | Available now (this skill) |
| Schema-check any of the six JSON documents | Available now (`cmd/schema-check`) |
| Public-safety scan of worktree and history | Available now (`cmd/publicscan`, `scripts/scan-all-commit-trees.sh`) |
| `discover`, `plan` subcommands | Documented in `docs/roadmap.md` only, not implemented |
| `apply`, `verify`, `rollback` subcommands | Documented in `docs/roadmap.md` only, not implemented |
| Free model or token for end users | Out of scope; see README and `docs/roadmap.md` |
| Cross-platform packaging | Out of scope; see `docs/roadmap.md` |

If a user asks for anything in the bottom three rows, point them at `docs/roadmap.md` and stop. Do not fake it.

## Task → references map

| Task | Read first |
|---|---|
| First time in a fresh clone | `references/onboarding.md` |
| Adopting or removing a member | `references/member-lifecycle.md` |
| Anything that touches credentials, paths, or machine identity | `references/safety.md` |
| Schema rejection, scanner finding, or broken reference link | `references/troubleshooting.md` |
| Official-source-first install guidance for one of the ten frozen members | `references/onboarding.md` (official sources section) |

## Five-stage learning loop

Every interaction with this skill ends with the same loop:

1. Observe (read repo state, ask user what they want).
2. Plan (describe the change in plain language, show the JSON it would produce).
3. Preview (run `cmd/schema-check` and `cmd/publicscan` against a copy or staged output).
4. Confirm (wait for the user's explicit go/no-go on anything that writes outside the repo).
5. Record (append a private log entry, then promote the lesson per step 5 of the hard rules).

## Honesty checks before you finish

- Did you change anything outside `.opencode/skills/`? Revert it; this skill owns no other surface.
- Does your change introduce a real hostname, username, IP, or absolute path? Replace with a placeholder.
- Does your change add an inline shell field to a JSON document? Schema decoding will reject it; do not write it.
- Did `go test ./...`, `scripts/qa-public-safety.sh ./fixtures/public-safe`, and `scripts/scan-all-commit-trees.sh` all pass? If not, fix before declaring done.