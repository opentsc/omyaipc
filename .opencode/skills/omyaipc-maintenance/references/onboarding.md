# Onboarding for a cloned user

You just cloned OMyAIPC. This page is the shortest safe path from "cold clone" to "I know what this repo does and does not do, and what the project-as-skill does and does not do."

## What this repo is, in one paragraph

OMyAIPC is a Linux-only workspace manager and contract for the local AI tools registered in this canonical root. `cmd/installer` can first-install OMyAIPC itself as a bundled clean public Mode B workspace; separately, `cmd/omyaipc` manages the OpenCode CLI binary through four commands. The skill at `.opencode/skills/omyaipc-maintenance/` is the single owned workflow for natural-language requests and adapts to Claude Code and Codex through thin portable adapters. Treat neither write surface as a generic multi-tool installer.

## Read in this order

1. `README.md` — current scope and the explicit list of things out of scope.
2. `docs/architecture.md` — public framework vs. private local state, plus the data flow.
3. `docs/roadmap.md` — what exists, what is queued, and what is explicitly not on the roadmap.
4. `PROJECT.md`, `DATA-CLASSIFICATION.md`, `SECURITY.md` — the governance envelope. Public credential and security questions route to `SECURITY.md`; there is no `security/` directory in the public repo, and the skill never invents one.
5. The canonical skill's `references/` pages — the playbook for actually using the repo.

If you only have ten minutes, stop after `docs/architecture.md`. The rest of the skill assumes you have read it.

## Run the four confidence checks

Run them in order. They confirm the repo matches its own claims:

```text
go test ./...
go vet ./...
gofmt -l cmd internal
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
go run ./cmd/schema-check catalog fixtures/schema/catalog.json
go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance
```

`go test ./...` runs the Go test suite across `cmd/` and `internal/`. The project-as-skill structural assertions live in `internal/skillcheck`; the rest is the unit-test set for the decoder, scanner, and the narrow OpenCode CLI manager. `go test` proves nothing about credentials, host facts, or the live safety gate; for those use `cmd/publicscan`, `scripts/scan-all-commit-trees.sh`, and `cmd/omyaipc` itself. `schema-check` and `publicscan` exit non-zero on any rule violation; their stdout lines are transient, not stored as structured receipts.

If any of those fails, do not push a change until you understand why. The output is usually self-explanatory; otherwise jump to `references/troubleshooting.md`.

## Build a local inventory before you do anything else

The repo deliberately has no real inventory. To plan any adopt or drop you need a private inventory file outside this checkout. A minimal pattern:

1. Pick an evidence root outside the repo, for example `<placeholder>/evidence`.
2. Generate an `observed-report.json` locally. The public repo does not provide a generic discover binary yet; record the data by hand or with your own helper until the engine lands.
3. Keep it private. The `.gitignore` already excludes `local-state/` and `backups/`; never move the file inside the repo, and never copy a private inventory or log directory into the public checkout.
4. Reference it from `canonical-plan.json` by its digest, not by path.

## What the executable write surface actually is

The public repo implements two independent narrow write surfaces. `cmd/installer` first-installs the bundled OMyAIPC Mode B workspace. `cmd/omyaipc` exposes four OpenCode CLI commands:

```text
go run ./cmd/omyaipc install   [--version x.y.z]
go run ./cmd/omyaipc upgrade   [--version x.y.z]
go run ./cmd/omyaipc rollback
go run ./cmd/omyaipc uninstall
```

Four subcommands, each with its own six-field preview-and-confirm shape (see `references/safety.md`). They are gated on Linux amd64, glibc, a non-root user, no installed OpenCode Desktop at `/opt/OpenCode/ai.opencode.desktop`, no active same-UID OpenCode or OpenCode Desktop process, and an `$HOME/.local/bin/opencode` that is either absent or the OMyAIPC-managed activation symlink. When `--version` is omitted the binary resolves the latest release from the live `anomalyco/opencode` GitHub Releases API during execution; the preview never names the resolved version or the upstream SHA-256. The binary's stdout disclosure is `installed <v> sha256:<64hex>` for a fresh install, `upgraded <v> sha256:<64hex>` for an upgrade, `rolled back to <v>` for `rollback`, and `uninstalled` for `uninstall`. They exchange `current` and `previous` binaries in the managed root, and never touch OpenCode's own config, data, or cache. Doctor stays read-only and never invokes these commands.

The workspace installer uses the workspace selector `bundled payload` and has no version field. It verifies payload content from the public export allowlist against a SHA-256 manifest, writes `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace`, creates `$HOME/.local/bin/omyaipc` to execute `opencode <workspace>`, and creates an XDG desktop entry. Linux amd64, glibc, and non-root execution are required. Existing OpenCode CLI and Go commands are reused unchanged; missing commands are installed only for the current user after official size and SHA-256 verification. OpenCode Desktop is never installed. The installer requires a six-field preview plus final modal confirmation, refuses overwrite, has no workspace upgrade or uninstall, and never ships private files.

For any other member — Claude, Codex, Paperclip, WorkBuddy, ULW, Pi, Ollama, ComfyUI, Paseo — the skill will not invent an executable path. It defers to the member's verified local runbook and script, or to the official-source install page. See `references/member-lifecycle.md` for the per-member pattern.

## Workspace states the skill recognises

The skill recognises three workspace states. The mode is determined by which canonical-private markers exist and whether any private residue has leaked into what should be a clean public clone.

- **Mode A — Private canonical workspace.** Both canonical-private markers are present on this checkout: `inventory.md` (the version/path/port fact source) AND `.opencode/skills/aitools-maintenance/` (the private aitools-maintenance skill folder). Per-member `README.md`, `<member>/knowledge/`, and `logs/` are expected in this mode and the local-first `aitools-maintenance` skill applies on top of this canonical skill.
- **Mode B — Public clone.** Neither canonical-private marker is present AND the checkout is clean public. A clean public clone is allowed to carry normal `.git` repository metadata — that is ordinary VCS bookkeeping, not private residue. What makes a clone **not** clean is private residue: `.omo/`, `.evidence/`, a `private-state/` segment, a `logs/` segment, `<member>/knowledge/` private directories, sibling `.opencode/` directories that the canonical skill did not author (i.e. anything other than `.opencode/skills/omyaipc-maintenance/`, `.agents/skills/`, `.claude/skills/`), per-member `backups/` or `runtime/` segments, or any other path that should have stayed in Mode A. Mode B carries none of those private paths, but it may carry `.git/`. Per-member public facts come from `members/<id>/README.md`; private evidence lives outside the checkout at `<placeholder>/evidence/...`. The skill does not invent any of the private paths and never copies them in from Mode A. The export boundary also excludes `.git/` even from Mode B; see `docs/architecture.md`.
- **Mode C — Incomplete or mixed.** Anything else: only one of the canonical-private markers present, or neither present but with private residue, or partial inventory, or any other sign that the workspace is neither cleanly Mode A nor cleanly Mode B. The skill stops, asks the user which mode they intend, and only runs read-only gates (`go test ./...`, `go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance`, `./scripts/doctor.sh --json`) until the user confirms. `scripts/omyaipc-verify-kb.sh` itself raises an "incomplete private root" or "unknown project root" error when its own mode check disagrees.

If you cannot place the workspace into A, B, or C with certainty, treat it as C until the user clarifies.

## OpenCode self-upgrade is an exit-and-terminal handoff (kept separate from install)

OpenCode self-upgrade is a different scenario from a fresh install. The lifecycle cannot replace the binary that is currently executing it; the active-process safety gate blocks in-session upgrades. The handoff is explicit, and OMyAIPC does not hand self-upgrade to upstream, to any other tool, or to any external Agent:

1. Quit OpenCode in its current terminal (`Ctrl+C` or `opencode exit`).
2. Open a fresh terminal whose `$PATH` resolves to the previously installed binary.
3. From that terminal, run `go run ./cmd/omyaipc upgrade [--version x.y.z]` after the user confirms the six-field preview.
4. Verify with `<new-path> --version` in the new terminal. `<new-path> --version` reports only the OpenCode version (e.g. `opencode <v>`); the digest was already disclosed by step 3's stdout line and is not echoed here.
5. Start a fresh OpenCode session so the new binary is the one being run.

Treating self-upgrade as in-session is a misread of the safety gate. This section is intentionally separate from the install-residual rules in `references/safety.md`; self-upgrade is an exit-and-terminal handoff, not a recovery path that involves cleaning up the managed tree.

## Official-source-first install guidance for non-OpenCode members

For each of the nine other registered members the rule is the same: never install from a script copied into this repo. Instead:

- Pull the install command from the upstream documentation (project website, official GitHub README, or the maintainer's published page) linked from `members/<id>/README.md`.
- Quote it in chat with the user so they can verify the URL and the command text.
- Ask the user to run it themselves; do not execute install steps on their behalf.
- Record the resulting version and data directory (both as placeholders) in the user's private `observed-report.json` under the user's private evidence root, never inside the canonical root.

The skill does not bundle install scripts because doing so would weaken trust. If a member's upstream page moves, tell the user; do not chase it silently.

## What you should not do in the first ten minutes

- Do not commit anything that contains a real hostname, username, IP, or absolute path.
- Do not invent an `observed-report.json` with made-up data and commit it. Observed reports are private; the public repo only carries synthetic fixtures.
- Do not try to run `omyaipc apply`, `omyaipc plan`, or any other subcommand outside the four above. They do not exist; suggesting them would mislead the user.
- Do not propose a free model endpoint as a permanent feature. The README explicitly disclaims that.
- Do not edit the adapters in `.agents/skills/` or `.claude/skills/` independently of the canonical skill. Adapters mirror frontmatter; canonical owns content.
- Do not look for a `security/` directory in the public root. There isn't one; routing credential or security questions is the job of `SECURITY.md` and the user's private evidence root.
- Do not run OpenCode self-upgrade from inside the running OpenCode session. Quit, switch to a fresh terminal, then run the lifecycle from there (see the self-upgrade section above).
