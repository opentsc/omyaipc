# Sedimentation

This page is the single owner of the project's promotion pipeline. It describes how raw operational evidence becomes typed knowledge, then a declarative proposal that a human reviews and signs, and finally how the project verifies that the pipeline still holds. It exists so the loop can grow without any single step running autonomously.

## What is current vs what is future

The pipeline shape (logs to knowledge to declarative proposal to human review/signing) is documented as the project's intended shape. What is implemented today is **manual and human-reviewed**: the agent **drafts** each promotion step, the user reads it and signs, and the user **authors** the change. What is **not** implemented today is any autonomous path between steps. Specifically:

- Today the agent writes no source code, no skill content, no JSON document, and no script as a direct response to a `logs/` entry. The user signs and the user edits. The agent drafts; the agent does not author.
- Today the agent does not write `logs/` entries directly. It drafts a five-section Markdown record in chat for the user to author into the private evidence root; the user authors; the user is the only writer of `logs/`.
- Today the agent does not promote lessons. Promoting a log to knowledge, or a knowledge page to a declarative proposal, is started by the user in a session.
- Today there is no scheduler, no watcher, and no daemon. Promoting a log to knowledge, or a knowledge page to a declarative proposal, is started by a human in a session.
- Today there is no autopilot that converts a signed declarative proposal into a `cmd/omyaipc` invocation, into a `cmd/schema-check` write, or into a public export. The signature is approval of the rule change, not a license for the implementation step (see "Applying a signed proposal" below).
- The future shape is a governed self-evolution path with adversarial tests that reject direct code mutation by the agent; until then, "sedimentation" means a human-curated pipeline, not a closed loop.

## The promotion pipeline, in one diagram

```text
logs/ (private, append-only)
   |   every entry is a five-section record of one action
   v
typed knowledge
   |   - <member>/knowledge.md (index + highest-frequency runbook)
   |   - <member>/knowledge/<type>.md (scaled out per failure mode)
   |   - this skill's references/ pages (cross-tool playbook)
   v
declarative proposal
   |   a self-contained change that says what would change
   |   for the user, with a referent (digest) to the upstream evidence
   v
human review and signing
   |   a human reads the proposal, confirms the rule change,
   |   and signs the change before any code or document is touched
   v
verification (manual today; check the gate set)
    - scripts/omyaipc-verify-kb.sh
    - scripts/verify-kb.sh
    - go test ./...
    - go run ./cmd/publicscan
    - the Go gate set: gofmt, go vet, schema-check, qa-public-safety
    - bash tests/export-allowlist-test.sh
```

Each arrow is owned by a single page. The pipeline is the same line that runs in the project's `OMyAIPC` rules: promoted experience becomes a deterministic rule, and every rule change is gated by the same verification scripts the project already runs. Today every arrow is walked by a human; the future automation contract is described in `docs/roadmap.md` and is not yet testable.

## Four-step promotion log

Each step below is a single fact owner. Update the right page; the rest link to it.

### 1. Append-only private logs

The user's private `logs/` directory is the only place raw operational evidence lives. It is append-only: never rewrite, never delete, never rebase. The user is the only writer of `logs/`; the agent drafts entries in chat for the user to author. The leaf shape is a five-section Markdown record:

1. **Symptom** — what the user saw or what operation was attempted.
2. **Investigation** — which references, logs, and commands were checked, with key output.
3. **Operation** — the exact commands run, in order, with paths and arguments.
4. **Verification** — the output that confirmed the operation succeeded, and any follow-up checks. Note that stdout from the lifecycle or the gates is the **emitted success evidence** and stays plain evidence; it is never transformed by hand into a structured `install-receipt.json`, `install-lock.json`, or canonical-plan. The user may keep their own copy of the stdout in their private evidence root, but that copy remains a quoted plain line, not a structured artefact.
5. **Sedimentation** — a one-paragraph note on whether the lesson is reusable, and where it should be promoted. The agent drafts this paragraph; the user authors it.

Logs do not graduate. They keep showing the original, auditable record. The lessons they taught do.

### 2. Typed knowledge

A reusable lesson is promoted to a typed page. Three routes, one owner each:

| Route | Owner page | When to use it |
|---|---|---|
| Member-specific failure mode or recurring fix | `<member>/knowledge.md` (short index) plus `<member>/knowledge/<type>.md` (the runbook) | The lesson only applies to one registered member |
| Cross-tool workflow or runbook | This skill's `references/` folder, with a new `references/<topic>.md` if needed | The lesson affects more than one member or the skill itself |
| Project rule or schema change | `docs/architecture.md`, `docs/roadmap.md`, or this skill's `references/sedimentation.md` | The lesson changes a contract |

The promotion rule is "one fact, one owner." If a lesson fits two routes, split it: the member-specific part lives in the member folder, the cross-tool part lives in the skill's references. Do not duplicate.

### 3. Declarative proposal

A proposal is a self-contained Markdown document that explains what would change, why, and how the pipeline would verify it. The proposal has:

- A title and a one-sentence change statement.
- A summary of the evidence (linked `logs/` entry by digest, plus the typed knowledge page).
- A red-line of the change against the current file, with one red-line per touched file.
- The verification plan: which scripts will run, in what order, and what a green run looks like. Verification today produces transient stdout output (for example `valid schema=manifest path=...`, `exp-001 pass: ...`, `publicscan=pass`) which the human may quote in the proposal if they want to record it. The stdout is plain evidence and stays plain evidence; the human does not transform it into a structured `install-receipt.json`, `install-lock.json`, or canonical-plan by hand. There is no structured on-disk receipt today; structured artefacts are produced only by the future receipt/lock writers (Phase 3 Go engine), and that work is not implemented today.
- A rollback section: how to revert if the verification fails or the human declines.

The proposal is staged in a private draft location, not in the public repo. It is text, not code; committing the proposal does not mutate the project.

### 4. Human review and signing

No code or document is changed by the pipeline itself. Every change is reviewed by a human who:

- Reads the proposal and the linked evidence.
- Confirms the rule change matches the user's intent.
- Confirms the verification plan covers the claim.
- Confirms the rollback path is real.
- Signs the change in their own tool (commit author, review approval, or equivalent).

The pipeline never overrides a sign-off. If verification fails, the proposal is shelved or revised; the rules in `logs/` and the typed knowledge remain untouched.

## Applying a signed proposal

A signed declarative proposal is not a license to run `cmd/omyaipc` or any other lifecycle command. The signature approves the rule change the proposal describes; the implementation step still needs a fresh, in-session preview-and-confirm that names the exact command. Concretely:

- The same human (or any later human) must start a new session, show the six-field preview from `references/safety.md`, and ask for an explicit confirmation in that session.
- A sign-off from a previous session does not carry forward. Each new session starts untrusted.
- A sign-off on the rule change does not pre-approve the implementation. The two approvals are separate acts even when they share a session.
- For OpenCode CLI lifecycle work specifically, the session that applies the proposal also needs the OpenCode self-upgrade handoff if the proposal rewrites the opencode member itself.

Until a future phase implements a governed self-evolution pipeline, "applying" always means: human in the loop, preview in chat, explicit confirmation captured in the same session.

## What is forbidden by the pipeline

- **No autonomous code mutation.** The pipeline produces proposals, never patches. The agent never writes source code, skill content, JSON documents, or scripts as a response to a logs entry. The user signs and the user edits.
- **No writing `logs/` for the user.** The agent drafts; the user authors the entry into the private evidence root. The agent never writes a `logs/` file.
- **No promoting lessons.** The agent drafts the typed knowledge page or the proposal; the user is the only one who promotes. Promotion is a human act.
- **No skipping the typed knowledge step.** A lesson does not jump from `logs/` to a proposal. The proposal must point at the typed page that explains the rule.
- **No silent rewrites of `logs/`.** Logs are append-only. If a record is wrong, write a new entry that corrects it; do not edit the old one.
- **No "do it because the user said so" proposals.** A proposal that lacks evidence, a typed reference, or a verification plan is incomplete. Reject it and ask the user to provide the missing piece.
- **No new rule without a verification script.** Every promoted rule must be checked by an existing script (`scripts/omyaipc-verify-kb.sh`, `scripts/verify-kb.sh`, `scripts/qa-public-safety.sh`, `scripts/scan-all-commit-trees.sh`, `bash tests/export-allowlist-test.sh`, `go test ./...`, `go vet ./...`, `gofmt -l cmd internal`, `go run ./cmd/schema-check <kind> <path>`, `go run ./cmd/publicscan [root]`) or by a new script that is added in the same proposal and is itself reviewed.
- **No using brittle EXP ranges or case counts.** Talk in terms of "the complete EXP test suite" or "the entire EXP test suite" and reference the complete suite as a whole. Naming a current EXP range or count understates coverage and rots when the suite grows; the only stable statement is "the complete suite".
- **No structured on-disk receipt.** Verification today is transient stdout — the **emitted success evidence** of the lifecycle. Anyone claiming a structured `install-receipt.json`, `install-lock.json`, or `verify-result.json` from the live four-command lifecycle has misread the current code.

## Verification scripts, the project's gate set

The pipeline's verification step is identical to the project's existing public gate set. The promotion is complete only when the relevant scripts run green. Each script's output is transient stdout and stays plain evidence; copying it into the user's private evidence root is a manual act that preserves the plain-line form (no transformation into structured artefacts), and that hand-copy does not constitute a "receipt" or "lock" in the structured sense. Structured receipts and locks land only with the Phase 3 Go engine, which is not implemented today.

| Script | What it verifies |
|---|---|
| `bash scripts/omyaipc-verify-kb.sh` | Public core knowledge-base structure, link integrity |
| `bash scripts/verify-kb.sh` | Local private knowledge base structure, link integrity, per-member checks |
| `bash scripts/qa-public-safety.sh ./fixtures/public-safe` | Public-safety scanner over a fixture worktree |
| `bash scripts/scan-all-commit-trees.sh` | Public-safety scanner over every reachable commit history |
| `bash tests/export-allowlist-test.sh` | The entire public export test suite |
| `go test ./...` | Go test suite, including the `internal/skillcheck` structural checks for the canonical skill and the two adapters |
| `go vet ./...` | Go static analysis |
| `gofmt -l cmd internal` | Go formatting |
| `go run ./cmd/schema-check <kind> <path>` | That one `schema_version=1` document is decodable against its kind |
| `go run ./cmd/publicscan [root]` | Public-safety scanner over the working tree |

If a new rule cannot be checked by one of these scripts, the proposal must add a new script in the same change. The new script is itself a proposal artifact that is reviewed and signed.

## How to read this page

When you finish a real operational action, finish with this question:

> Where does the lesson belong? If nowhere, the action was a one-off and the `logs/` entry is the only record. If somewhere, follow the four steps in order, and stop at the human review step. The agent drafts the proposal; the user authors, promotes, and signs it. The implementation step still needs a fresh in-session confirmation.

When you review a proposal, finish with this checklist:

- Does the proposal cite a `logs/` entry and a typed page?
- Does the proposal list a verification script and prove the script passes?
- Does the proposal include a rollback path?
- Is the human review step a real signature, not a rubber stamp?
- Does the proposal ask for any work that requires a separate implementation confirmation (for example, a `cmd/omyaipc` invocation)? If so, the proposal must say so explicitly and must not pre-approve it.

If any answer is no, send the proposal back. The pipeline exists to make rule changes auditable, not autonomous, and "auditable" means a human can stop the loop at every step.
