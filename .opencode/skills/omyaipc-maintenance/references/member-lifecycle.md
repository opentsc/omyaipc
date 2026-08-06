# Member lifecycle

A "member" here is one of the ten frozen IDs in `internal/schema/members.go`. The list is fixed at ten; new IDs require replacing an existing one, not appending. This page covers how to adopt, configure, drop, and re-promote a member, while staying inside the public repo's safety envelope.

## The five JSON documents you will touch

| Document | Purpose | Where it lives |
|---|---|---|
| `catalog.json` | Static, frozen catalog of the ten members with capabilities and provenance | Public repo, `fixtures/schema/catalog.json` is the canonical reference shape |
| `desired-manifest.json` | What state you want (present or absent), what trust level, what capabilities, what secret references | User's private working copy, never the public repo |
| `observed-report.json` | What is currently installed on the user's machine | Private evidence root, never the public repo |
| `canonical-plan.json` | The deterministic diff between desired and observed | Private; can be referenced from chat by digest |
| `install-receipt.json` and `install-lock.json` | Per-step receipts and a final lock for rollback | Private evidence root, never the public repo |

The public repo carries only the first one as a fixture. The other five are produced and consumed by the user's private workflow.

## Adopt a member (read-only planning in this iteration)

In this iteration the engine cannot apply changes. The honest sequence is:

1. Open the user's private evidence root. Create or update `desired-manifest.json` with one entry per member you want to adopt. Set `state` to `present`, `trust` to either `reference-only` or `verified`, list capabilities from the fixed set (`observe`, `plan`, `install`, `upgrade`, `uninstall`, `configure`), and write `secret_refs` only as `env:<NAME>`, `keychain:<NAME>`, or `secret:<NAME>`.
2. Run `cmd/schema-check manifest <path>` against the draft. If it reports an error, fix the JSON and retry. Do not relax trust levels or add inline shell fields to bypass the validator; the validator's job is to refuse those.
3. Ask the user to confirm the draft in chat. Quote the JSON back so they can read it. Wait for an explicit yes.
4. Document the planned diff in plain language and stop. Apply is a roadmap item, not an action you take.

## Drop a member

Dropping is symmetric: set `state` to `absent` in the desired manifest, keep the same `trust` level the member had, and lock the version field to the currently observed one so a future apply would reverse rather than overwrite. Same five-stage loop as adoption.

## Re-promote trust from `reference-only` to `verified`

`reference-only` means the schema knows the member exists but the user has not proven the install works on their machine. `verified` means at least one local action succeeded and the receipt exists. Promotion requires a real receipt in the user's private evidence root. If the user cannot point to a receipt, do not promote.

## Things you must never do to a member

- Add a new member ID. The frozen list is part of the contract; growth happens by replacement.
- Set `trust` to anything outside `reference-only` or `verified`. Strings like `trusted`, `admin`, or `allow-all` are rejected by the schema and would weaken the trust model.
- Insert inline shell fields (`command`, `exec`, `script`, etc.) into a manifest. The decoder rejects them; trying is a tell that the author did not read the schema.
- Patch `canonical-plan.json` to skip a step. If the diff is wrong, fix the manifest and re-plan.

## What "rollback" means today

Rollback in this iteration is a planning concept. The user's private `install-lock.json` records the previously verified version. If the user wants to undo an adopt, the right move is a new manifest with `state: absent` and a follow-up manifest with `state: present` pinned to the older version. The Go engine to do this atomically is on the roadmap.

## When you finish

Confirm three things with the reader: which JSON document changed, where it lives (private path or public fixture), and what the next gate is (`cmd/schema-check` for JSON changes, this skill's preview step for anything else).