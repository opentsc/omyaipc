# Onboarding for a cloned user

You just cloned OMyAIPC. This page is the shortest safe path from "cold clone" to "I know what this repo does and does not do."

## What this repo is, in one paragraph

OMyAIPC (Open TSC – OMy AI PC) is a Chinese-first incubator for a deterministic AI PC tool manager. The public repo ships JSON Schema contracts (`schema_version=1`), a strict decoder, a public-safety scanner, and synthetic fixtures. The deterministic executor that installs, upgrades, verifies, and rolls back is on the roadmap only. Treat the repo as a published framework, not a runnable installer.

## Read in this order

1. `README.md` — current scope and the explicit list of things out of scope.
2. `docs/architecture.md` — public framework vs. private local state, plus the data flow.
3. `docs/roadmap.md` — what exists, what is queued, and what is explicitly not on the roadmap.
4. `PROJECT.md`, `DATA-CLASSIFICATION.md`, `SECURITY.md` — the governance envelope.

If you only have ten minutes, stop after `docs/architecture.md`. The rest of the skill assumes you have read it.

## Run the four confidence checks

Run them in order. They tell you the repo matches its own claims:

```text
go test ./...
./scripts/qa-public-safety.sh ./fixtures/public-safe
./scripts/scan-all-commit-trees.sh
go run ./cmd/schema-check catalog fixtures/schema/catalog.json
```

If any of those fails, do not push a change until you understand why. The output is usually self-explanatory; otherwise jump to `references/troubleshooting.md`.

## Build a local inventory before you do anything else

The repo deliberately has no real inventory. To plan any adoption you need a private inventory file outside this checkout. A minimal pattern:

1. Pick an evidence root outside the repo, for example `<placeholder>/evidence`.
2. Generate an `observed-report.json` locally (the public repo does not provide a discover binary yet; record the data by hand or with your own helper until the engine lands).
3. Keep it private. The `.gitignore` already excludes `inventory.md`, `local-state/`, and `backups/`; never move the file inside the repo.
4. Reference it from `canonical-plan.json` by its digest, not by path.

## Official-source-first install guidance

For each of the ten frozen members (`opencode`, `claude`, `codex`, `paperclip`, `workbuddy`, `ulw`, `pi`, `ollama`, `comfyui`, `paseo`) the rule is the same: never install from a script copied into this repo. Instead:

- Pull the install command from the upstream documentation (project website, official GitHub README, or the maintainer's published page).
- Quote it in chat with the user so they can verify the URL and the command text.
- Ask the user to run it themselves; do not execute install steps on their behalf.
- Record the resulting version and data directory (both as placeholders) in the user's private `observed-report.json`.

The skill does not bundle install scripts because doing so would weaken trust. If a member's upstream page moves, tell the user; do not chase it silently.

## What you should not do in the first ten minutes

- Do not commit anything that contains a real hostname, username, IP, or absolute path.
- Do not invent an `observed-report.json` with made-up data and commit it. Observed reports are private; the public repo only carries synthetic fixtures.
- Do not try to run `omyaipc discover` or `omyaipc apply`. Those binaries do not exist in this iteration; suggesting them would mislead the user.
- Do not propose a free model endpoint as a permanent feature. The README explicitly disclaims that.

## When you finish onboarding

Close with one short paragraph for the reader: what you read, what checks passed, what you declined to do, and the next concrete action.