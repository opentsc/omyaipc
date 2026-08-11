# Troubleshooting

Symptom to entry map for everything this skill touches. Read this only when something failed; otherwise jump to `references/onboarding.md`.

## Schema validator rejected my JSON

`go run ./cmd/schema-check <kind> <path>` exits non-zero with one or more `schema: <field>: <rule>` lines. The fix is almost always in the draft, not in the repo.

1. Read the first error and find the field path (e.g. `members[2].capabilities`).
2. Open the matching doc in `docs/architecture.md` and the relevant fixture under `fixtures/schema/`.
3. Common root causes, in rough order of frequency:
   - A trust level outside `reference-only` and `verified`. Revert to one of those.
   - A capability not in the fixed set. Allowed values: `observe`, `plan`, `install`, `upgrade`, `uninstall`, `configure`.
   - A secret reference not of the form `env:<NAME>`, `keychain:<NAME>`, or `secret:<NAME>`. Replace any literal value with a named reference.
   - An inline shell field accidentally introduced (`command`, `exec`, `script`, and so on). Delete it; the schema is the contract.
   - A duplicate key or an unknown field. The decoder uses `DisallowUnknownFields`, so unknown keys fail fast.
   - A kind outside the six CLI short kinds (`catalog`, `manifest`, `observed`, `plan`, `receipt`, `lock`). The binary rejects it as `unknown schema kind`; pick the right kind.
4. Fix the draft, re-run `go run ./cmd/schema-check <kind> <path>` against a copy in `/tmp/`, then move it back into the user's private root.

## Public-safety scanner flagged a file

`go run ./cmd/publicscan [root]` prints one line per finding on stdout in the form `class=<X> path=<P> line=<N> detail=<D>`. The class is one of `credential`, `identity`, `absolute-path`, `raw-log`, or `forbidden-root`. The output is transient plain evidence; the scanner does not write findings to a file and no script transforms stdout into a structured receipt by hand. To see the output the skill shows it back; to keep it long-term, copy it into the user's private evidence root by hand.

| Class | What it caught | Fix |
|---|---|---|
| `credential` | A `username`, `password`, `api_key`, `token`, `secret`, or known token shape (`sk-`, `ghp_`, `AKIA`, `bearer ...`) on a single line | Replace the value with `<redacted>` or a named reference; if it is your example, you wrote a real-looking secret by mistake |
| `identity` | A `username`, `hostname`, `login`, `machine`, or IP-shaped value | Use `<user>`, `<hostname>`, `<private-ip>`, or a synthetic `example-*` value |
| `absolute-path` | A path that starts with `/home/`, `/root/`, `/opt/`, `/mnt/`, `/media/`, `/volumes/`, `/run/user/`, `/srv/`, or `/data/` | Rewrite as `<home>/<user>/...` or move the example into the private root |
| `raw-log` | A `.log`, `.log.json`, or `.jsonl` file, or a path inside a `logs/` segment | Move the file out of the repo or convert the example to synthetic text inside a Markdown block |
| `forbidden-root` | A path containing a root or segment that `cmd/publicscan` owns, including `.omo`, `.evidence`, `logs`, `backups`, `runtime`, or `local-state` | Move the file or rename the segment; do not try to commit from these roots |

`.git/` is not on the forbidden-root list — it is normal repository metadata. The export boundary excludes `.git/` even when the working tree is otherwise Mode B clean; that exclusion is enforced by `tests/export-allowlist-test.sh`, not by `cmd/publicscan`. Mode B residue such as `private-state`, `members/<id>/knowledge.md`, `members/<id>/knowledge/`, or private `.opencode` siblings is owned by `scripts/omyaipc-verify-kb.sh` and `scripts/export-public.sh`; do not claim `cmd/publicscan` detects those shapes.

If you cannot make a finding disappear without weakening the rule, stop and ask the user. Do not edit the scanner to silence a real signal.

## A reference link is broken

Markdown link checks belong to `scripts/omyaipc-verify-kb.sh` (its `check_markdown_links` walks `README.md`, `README.en.md`, `CLAUDE.md`, `PROJECT.md`, `CONTRIBUTING.md`, `SECURITY.md`, `DATA-CLASSIFICATION.md`, `CODE_OF_CONDUCT.md`, `CHANGELOG.md`, `docs`, `members`, `fixtures/schema`, `.opencode`, `.agents`, `.claude`). It flags any relative Markdown link whose target does not exist on disk. Run:

```text
bash scripts/omyaipc-verify-kb.sh
```

If the script reports `missing Markdown link: <file> -> <target>`, the link in `<file>` points to a file that does not exist. Rewrite the link to the actual filename. The public-safety scanner (`go run ./cmd/publicscan`) does not own link checks; do not use it for that.

## Skill shape test failed

`go test ./...` runs Go's package tests across `cmd/` and `internal/`. The structural assertions relevant to the project-as-skill contract live in `internal/skillcheck`, which proves only the project-as-skill shape — not safety, not link integrity, not the live safety gate. The contract is the exact bytes / exact body / exact `CLAUDE.md` content described below:

- `.opencode/skills/omyaipc-maintenance/SKILL.md` exists.
- The canonical file's frontmatter parses to a YAML frontmatter block whose keys parse to the exact strings the test asserts (frontmatter `name` equals `omyaipc-maintenance`; `description` is non-empty and contains at least one trigger keyword).
- `references/onboarding.md`, `references/member-lifecycle.md`, `references/safety.md`, `references/troubleshooting.md`, and `references/sedimentation.md` all exist and are non-empty.
- The two thin portable adapters (`.claude/skills/omyaipc-maintenance/SKILL.md` and `.agents/skills/omyaipc-maintenance/SKILL.md`) each have frontmatter that is byte-exact with the canonical frontmatter, and each body exactly equals its host-specific minimal pointer body (the canonical-path pointer is present and the literal `references/` substring is absent).
- `CLAUDE.md` exists and exactly equals the machine-loaded three-line entry contract that `@AGENTS.md` is the first content line.

What this test does NOT prove: there are no credentials, real hosts, or raw logs in any commit (use `go run ./cmd/publicscan .` and `scripts/scan-all-commit-trees.sh`); the lifecycle is safe on this host today (use `go run ./cmd/omyaipc <subcommand>` directly with the binary's own gate); the public export contents are within the allowlist (use `bash tests/export-allowlist-test.sh`); Markdown links across the docs resolve (use `bash scripts/omyaipc-verify-kb.sh`). The failing test name tells you which structural assertion broke. Restore the missing file, fix the frontmatter, or rewrite the offending line, then re-run the full gate set.

## Portable adapter check failed

The same `internal/skillcheck` test also asserts that the two thin portable adapters stay in sync with the canonical file:

- `.agents/skills/omyaipc-maintenance/SKILL.md` (Codex) and `.claude/skills/omyaipc-maintenance/SKILL.md` (Claude Code) must both exist.
- Each adapter's frontmatter bytes must equal the canonical frontmatter bytes. Fix by re-copying the canonical frontmatter lines verbatim into the adapter; whitespace, key order, and value content matter for the byte-exact check.
- Each adapter body must exactly equal the host-specific minimal pointer body pinned in `internal/skillcheck`; extra workflow prose or `references/` links fail the contract.

If `frontmatter bytes mismatch` is reported, update the canonical file first, then mirror its frontmatter verbatim into both adapters. If `adapter body mismatch` is reported, restore the exact host-specific pointer body. If `CLAUDE.md content mismatch` is reported, restore the exact root entry contract.

## `cmd/publicscan .` complains about `.git/`

This is expected. The scanner walks the working tree as given, so `.git/` is in scope. The official check is `scripts/scan-all-commit-trees.sh`, which extracts each reachable commit into a temporary tree and scans only the committed contents. Use the script, not `cmd/publicscan .`, for the full history.

## The OpenCode CLI lifecycle refused to run

`go run ./cmd/omyaipc <subcommand>` exits non-zero with a safety gate message. The current gate is run **once, before staging the release**, not rechecked immediately before each write. The current gate blocks:

- A non-Linux host, a non-amd64 architecture, or a musl libc. The lifecycle is glibc-only.
- A root user. The binary refuses with `safety blocked: root execution is forbidden`. Root is a hard refusal, not a recoverable situation the skill helps with. Run as a normal user; do not retry under `sudo`, `pkexec`, or a `setuid` wrapper. If the host only exposes a root account, that is an environment problem to fix, not a flag to flip.
- An installed OpenCode Desktop at `/opt/OpenCode/ai.opencode.desktop`. The binary refuses with `safety blocked: OpenCode Desktop is present`. Removing Desktop is not something the lifecycle performs; the user uninstalls Desktop through its own uninstaller if and only if they choose to.
- An active same-UID `opencode` or OpenCode Desktop process. The binary refuses with `safety blocked: active OpenCode process pid <n>`. For a self-upgrade, this is the expected response; see the OpenCode self-upgrade handoff in `references/safety.md`. Otherwise the user stops the process.
- A `$HOME/.local/bin/opencode` that exists but is not the OMyAIPC-managed activation symlink pointing at the managed `current`. The binary refuses with `safety blocked: activation is not the managed current symlink`. Relinking by hand is not something the lifecycle does; the user removes or backs up the foreign link themselves and re-runs the preview.

For `install` specifically, the binary additionally rejects residual managed-tree paths. Install refuses when any of the following exists at preview time:

- A residual `current` (a previous managed binary at `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode/current/opencode`) — install rejects with `ErrSafety`. Recovery: `go run ./cmd/omyaipc uninstall` (which clears the whole managed root) or finish a pending upgrade with `go run ./cmd/omyaipc upgrade` / `rollback`.
- A residual `previous` (a stale binary in the `previous` slot) — install rejects with `ErrSafety`. Recovery: a clean `uninstall` clears the managed root, including `previous`.
- A residual `state` (`state.json` left from a prior lifecycle) — install rejects with `ErrSafety`. Recovery: a clean `uninstall` removes the managed root and its `state.json`.
- A residual `activation` (a foreign link at `$HOME/.local/bin/opencode`) — install rejects with `ErrSafety`. Recovery: the user removes the foreign link themselves; the skill does not unlink on the user's behalf.

The skill does not improvise cleanup on the user's behalf. For each rejected residual, surface the residual and the matching recovery step before asking for confirmation.

Reproduce the gate by running `go run ./cmd/omyaipc <subcommand>` with the offending environment still in place. The binary prints a single, specific reason on stderr; fix that reason (as the user, on the user's terms), then re-preview before re-confirming.

For a hash or size mismatch on the downloaded asset, the binary also blocks execution. Re-run the preview so the user can re-confirm; if the upstream release page has changed, the user re-pins `--version` from the new metadata and re-confirms.

For self-upgrade specifically, the active-process gate is the expected outcome; restart the lifecycle from a fresh terminal after the running OpenCode process has quit. The skill explains the handoff in `references/safety.md`.

## The OMyAIPC workspace installer refused to run

Keep workspace-installer failures separate from later OpenCode CLI lifecycle failures. `cmd/installer` requires Linux amd64, glibc, and non-root execution. It reuses existing OpenCode CLI and Go commands unchanged. When a command is missing, it downloads the latest official release for the current user and verifies size plus SHA-256 before activation. OpenCode Desktop is not installed; when OpenCode CLI must be bootstrapped, an installed Desktop or active OpenCode process remains a safety blocker.

The installer also stops if a managed workspace target would be overwritten or if its bundled public-export payload does not match the SHA-256 manifest. It has no version field or remote release fallback, and there is no workspace upgrade or uninstall recovery command to suggest. Surface the failed prerequisite or collision and stop rather than inventing cleanup, receipts, versions, or remote behavior.

## The user wants something the engine does not implement

Three cases show up often:

- "Can you install member X for me?" Answer: depends on the member. For opencode, point at the `cmd/omyaipc install` preview in `references/safety.md`. For any other member, walk the verified local runbook in that member's `README.md` and `knowledge/`, or point at the official-source install page. Never claim a generic `apply` exists.
- "Can you give me a free token?" Answer: no. The README and `docs/roadmap.md` both state OMyAIPC does not provide or guarantee third-party model endpoints. Suggest the user pick their own provider and configure their own credentials.
- "Can you run the lifecycle unattended?" Answer: no. Every state change is user-initiated and user-confirmed; the binary does not run without an explicit command.

In all three cases, do not improvise a workaround. The honesty rule in the main `SKILL.md` is part of the skill.

## When nothing on this page matches

Re-read `references/safety.md`. If the symptom is "the user is asking me to do something risky," the fix is to refuse and quote the relevant rule. The scanner is the safety net, but a careful reply is the first line.
