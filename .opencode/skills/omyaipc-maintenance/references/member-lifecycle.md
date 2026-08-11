# Member lifecycle

A "member" here is one of the ten registered IDs in `internal/schema/members.go`. The list is fixed at ten; new IDs require replacing an existing one, not appending. This page covers how to adopt, drop, configure, and re-promote a member, while staying inside the public repo's safety envelope.

## What "lifecycle" actually means today

Two layers, treated differently:

1. **Executable writes** — two independent narrow code paths exist. `cmd/installer` first-installs the bundled public Mode B OMyAIPC workspace. The `cmd/omyaipc` binary separately manages exactly four subcommands for the OpenCode CLI binary on Linux amd64, glibc, non-root:
   - `go run ./cmd/omyaipc install [--version x.y.z]`
   - `go run ./cmd/omyaipc upgrade [--version x.y.z]`
   - `go run ./cmd/omyaipc rollback`
   - `go run ./cmd/omyaipc uninstall`

   Every other member's lifecycle is runbook-driven, not engine-driven.
2. **Plan and intent documents** — the six JSON shapes (`catalog.json`, `desired-manifest.json`, `observed-report.json`, `canonical-plan.json`, `install-receipt.json`, `install-lock.json`) are the contract for proposing, reviewing, and recording changes. The public repo carries the schemas and fixtures; the user's private workflow owns the live documents.

The skill never claims that a generic `apply` step exists for non-OpenCode members. When a user asks to install Claude, Codex, Paperclip, or any other registered tool, the answer is to use the verified local runbook or the official-source install page, not to invoke a non-existent subcommand.

## The six JSON documents you will touch

The lifecycle is shaped by six `schema_version=1` documents. `go run ./cmd/schema-check <kind> <path>` validates them with the short kinds shown below; a kind outside the list is rejected as `unknown schema kind`. The schema names in the JSON header are the second-column filenames; the CLI short kinds are what you actually type.

| Document filename | CLI short kind | Purpose | Where it lives |
|---|---|---|---|
| `catalog.json` | `catalog` | Static, frozen catalog of the ten members with capabilities and provenance | Public repo, `fixtures/schema/catalog.json` is the canonical reference shape |
| `desired-manifest.json` | `manifest` | What state you want (present or absent), trust level, capabilities, secret references | User's private working copy, never the public repo |
| `observed-report.json` | `observed` | What is currently installed on the user's machine | Private evidence root, never the public repo |
| `canonical-plan.json` | `plan` | The deterministic diff between desired and observed | Private; can be referenced from chat by digest |
| `install-receipt.json` | `receipt` | Per-step receipt for one applied step | Private evidence root, never the public repo |
| `install-lock.json` | `lock` | Final lock for rollback from the last fully verified state | Private evidence root, never the public repo |

The public repo carries `catalog.json` as a fixture. The other five are produced and consumed by the user's private workflow. Today none of those five are produced by `cmd/omyaipc`: the lifecycle's only success artefact is the **emitted success evidence** — a single stdout line (`installed <v> sha256:<64hex>`, `upgraded <v> sha256:<64hex>`, `rolled back to <v>`, or `uninstalled`; the digest appears only on `install` and `upgrade` because `rollback` and `uninstall` do not re-fetch an asset). The stdout line is plain evidence and stays plain evidence; the user does not transform it into `install-receipt.json` or `install-lock.json` by hand. The Go engine that writes those JSON files automatically is part of Phase 3 and is not implemented today.

## Adopt a member (read-only planning, plus runbook execution for non-OpenCode members)

The honest sequence has two branches.

**General plan branch (all members):**

1. Open the user's private evidence root. Create or update `desired-manifest.json` with one entry per member you want to adopt. Set `state` to `present`, `trust` to either `reference-only` or `verified`, list capabilities from the fixed set (`observe`, `plan`, `install`, `upgrade`, `uninstall`, `configure`), and write `secret_refs` only as `env:<NAME>`, `keychain:<NAME>`, or `secret:<NAME>`.
2. Run `go run ./cmd/schema-check manifest <staging copy>` against the draft. The binary prints `valid schema=manifest path=<staging>` on stdout on success; that stdout line is the only verification artefact, and the skill shows it back to the user. If the kind is wrong or the JSON trips a rule, the binary exits non-zero with `schema: <field>: <rule>`. Fix the JSON and retry. Do not relax trust levels or add inline shell fields to bypass the validator.
3. Ask the user to confirm the draft in chat. Quote the JSON back so they can read it. Wait for an explicit yes.
4. Document the planned diff in plain language and decide the next step.

**OMyAIPC workspace branch (executable):**

- `cmd/installer` first-installs OMyAIPC itself as a clean bundled Mode B workspace at `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/workspace`. Its workspace selector is `bundled payload`; it has no version field. It creates `$HOME/.local/bin/omyaipc` to execute `opencode <workspace>` plus an XDG desktop entry. It requires Linux amd64, glibc, and non-root execution. Existing OpenCode CLI and Go commands are reused unchanged; missing commands may be installed for the current user from verified official release metadata. OpenCode Desktop is never installed. A six-field preview and final modal confirmation are mandatory. Existing targets are not overwritten; workspace upgrade and uninstall do not exist; private files never ship.

**OpenCode CLI branch (executable):**

- After the plan is approved for the opencode member, the user invokes one of the four separately listed commands above. The binary resolves the latest release against the live `anomalyco/opencode` GitHub Releases API (or honors an exact `--version` from the user), verifies the release metadata has both a size and a SHA-256 digest, verifies both against the downloaded asset, extracts exactly one regular executable named `opencode` at the archive root, stages the binary in a temp directory, runs `--version` in isolation, and only then promotes the release into the managed root. The emitted success evidence is the stdout line `installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`. Install additionally rejects any residual `current` / `previous` / `state` / `activation` as `ErrSafety` (see `references/safety.md`); the recovery path is `go run ./cmd/omyaipc uninstall` or finishing the pending `upgrade` / `rollback`.
- `go run ./cmd/schema-check catalog fixtures/schema/catalog.json` and `go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance` are still the verification gates before and after the write. Never run the four subcommands without the six-field preview from `references/safety.md`; ask for and receive an explicit confirmation in the same session before invoking the binary.

**Other members (runbook branch):**

- Walk the user through the verified local runbook in that member's `README.md` and `knowledge/`. Have the user run the upstream install command themselves. Record the resulting version and data directory as placeholders in their private `observed-report.json` (under the user's private evidence root outside the canonical root). The skill does not execute install steps on the user's behalf.

## Drop a member

Dropping is symmetric: set `state` to `absent` in the desired manifest, keep the same `trust` level the member had, and lock the version field to the currently observed one so a future apply would reverse rather than overwrite. For the opencode member, follow the plan with `go run ./cmd/omyaipc uninstall`. The same five-stage loop applies to every branch.

## Re-promote trust from `reference-only` to `verified`

`reference-only` means the schema knows the member exists but the operator has not proven the install works on their machine. `verified` means at least one local action succeeded and the operator has captured evidence of it. Promotion today is a manual act: copy the lifecycle stdout line into the private evidence root and update `desired-manifest.json` to set `trust` to `verified`. Do not create an `install-receipt.json` by hand and do not promote automatically on the skill's word; the promotion requires the operator's captured stdout plus a manual version re-check. The future Go engine that writes a schema-valid `install-receipt.json` directly from a governed lifecycle is Phase 3 work.

For the opencode member, the captured artefact is the single stdout line (`installed <v> sha256:<64hex>` / `upgraded <v> sha256:<64hex>` / `rolled back to <v>` / `uninstalled`) saved alongside the user's manual re-read of `~/.local/bin/opencode --version`. For other members, the captured artefact is whatever the verified local runbook produced.

## Things you must never do to a member

- Add a new member ID. The frozen list is part of the contract; growth happens by replacement.
- Set `trust` to anything outside `reference-only` or `verified`. Strings like `trusted`, `admin`, or `allow-all` are rejected by the schema and would weaken the trust model.
- Insert inline shell fields (`command`, `exec`, `script`, etc.) into a manifest. The decoder rejects them; trying is a tell that the author did not read the schema.
- Patch `canonical-plan.json` to skip a step. If the diff is wrong, fix the manifest and re-plan.
- Run `cmd/omyaipc` with a subcommand outside `install`, `upgrade`, `rollback`, `uninstall`. The binary rejects unknown commands; trying is a tell that the skill content was not read.
- Run the lifecycle on a non-Linux host, as root, or with Desktop or an active opencode process still running. The safety gate blocks the operation; do not try to bypass it. The skill does not propose uninstalling OpenCode Desktop, relinking `$HOME/.local/bin/opencode`, or killing the user's opencode process in order to satisfy the gate. The gate is a refusal.
- Re-link `~/.local/bin/opencode` to a binary the user downloaded outside the binary's managed root. The link is part of the contract; the rollback path depends on it. Re-linking is not "recovery" the skill performs; it is a precondition the user must establish on their own.

## What "rollback" means today

Rollback in the public repo means the OpenCode CLI lifecycle's `rollback` subcommand, which swaps `current` and the single `previous` binary inside the managed root. It does not roll back OpenCode's configuration, data, state, or cache. It does not retain a multi-version history.

For other members, rollback is a planning concept: the user's private `install-lock.json` records the previously verified version. To undo an adopt, write a new manifest with `state: absent` and a follow-up manifest with `state: present` pinned to the older version, then walk the verified local runbook for that member. The Go engine to do this generically across members is on the roadmap.

## When you finish

Confirm three things with the reader: which JSON document changed, which branch was followed (OMyAIPC workspace installer, OpenCode CLI, runbook, or plan-only), and what the next gate is (`go run ./cmd/schema-check <kind> <path>` for JSON changes against a staging copy, the workspace install preconditions, the binary's safety gate for OpenCode lifecycle, or the member's verified runbook for other members).

## Workspace states the skill recognises

The lifecycle assumes a known workspace mode. The skill recognises three:

- **Mode A — Private canonical workspace.** `inventory.md`, per-member `README.md`, `<member>/knowledge/`, and `logs/` exist on this checkout, so the local-first `aitools-maintenance` playbook is also reachable. Local evidence is on this checkout under `logs/`.
- **Mode B — Public clone.** The private files above are absent and must not be invented. Per-member public facts come from `members/<id>/README.md`; private evidence lives outside the checkout at a user-chosen `<placeholder>/evidence/...` path.
- **Mode C — Incomplete or mixed.** A workspace that has partial inventory, a stray `logs/`, or any other sign that it is neither fully private nor fully public. The skill stops, asks the user which mode they intend, and does not silently absorb private data into the canonical root or invent files that are missing. Until the user confirms the mode, the skill only runs read-only gates (`go test ./...`, `go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance`, `./scripts/doctor.sh --json`).

If you cannot place the workspace into one of A, B, or C with certainty, treat it as C until the user clarifies.

## Applying a signed proposal

A signed declarative proposal is not a license to run `cmd/omyaipc` or any other lifecycle command. The signature approves the rule change the proposal describes; applying the proposal still needs a fresh same-session confirmation that names the exact lifecycle command and follows the six-field preview from `references/safety.md`. A human sign-off from a previous session does not carry forward into a new session, and a sign-off on the rule does not pre-approve the implementation step. The skill must show the preview again and ask for confirmation in the session that will perform the work.
