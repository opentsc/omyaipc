# Troubleshooting

Symptom to entry map for everything this skill touches. Read this only when something failed; otherwise jump to `references/onboarding.md`.

## Schema validator rejected my JSON

`cmd/schema-check <kind> <path>` exits non-zero with one or more `schema: <field>: <rule>` lines. The fix is almost always in the draft, not in the repo.

1. Read the first error and find the field path (e.g. `members[2].capabilities`).
2. Open the matching doc in `docs/architecture.md` and the relevant fixture under `fixtures/schema/`.
3. Common root causes, in rough order of frequency:
   - A trust level outside `reference-only` and `verified`. Revert to one of those.
   - A capability not in the fixed set. Allowed values: `observe`, `plan`, `install`, `upgrade`, `uninstall`, `configure`.
   - A secret reference not of the form `env:<NAME>`, `keychain:<NAME>`, or `secret:<NAME>`. Replace any literal value with a named reference.
   - An inline shell field accidentally introduced (`command`, `exec`, `script`, and so on). Delete it; the schema is the contract.
   - A duplicate key or an unknown field. The decoder uses `DisallowUnknownFields`, so unknown keys fail fast.
4. Fix the draft, re-run `cmd/schema-check` against a copy in `/tmp/`, then move it back into the user's private root.

## Public-safety scanner flagged a file

`cmd/publicscan <path>` prints one line per finding in the form `class=<X> path=<P> line=<N> detail=<D>`. The class is one of `credential`, `identity`, `absolute-path`, `raw-log`, or `forbidden-root`.

| Class | What it caught | Fix |
|---|---|---|
| `credential` | A `username`, `password`, `api_key`, `token`, `secret`, or known token shape (`sk-`, `ghp_`, `AKIA`, `bearer ...`) on a single line | Replace the value with `<redacted>` or a named reference; if it is your example, you wrote a real-looking secret by mistake |
| `identity` | A `username`, `hostname`, `login`, `machine`, or IP-shaped value | Use `<user>`, `<hostname>`, `<private-ip>`, or a synthetic `example-*` value |
| `absolute-path` | A path that starts with `/home/`, `/root/`, `/opt/`, `/mnt/`, `/media/`, `/volumes/`, `/run/user/`, `/srv/`, or `/data/` | Rewrite as `<home>/<user>/...` or move the example into the private root |
| `raw-log` | A `.log`, `.log.json`, or `.jsonl` file, or a path inside a `logs/` segment | Move the file out of the repo or convert the example to synthetic text inside a Markdown block |
| `forbidden-root` | A path containing `.git`, `.omo`, `.evidence`, `logs`, `inventory.md`, `backups`, `runtime`, or `local-state` | Move the file or rename the segment; do not try to commit from these roots |

If you cannot make a finding disappear without weakening the rule, stop and ask the user. Do not edit the scanner to silence a real signal.

## A reference link is broken

The Markdown in this skill uses relative links into `references/`. The simplest check:

```text
go run ./cmd/publicscan .opencode/skills/omyaipc-maintenance
```

If the scanner returns zero findings and the file shape test (see "Skill shape test failed" below) passes, every linked reference exists. If a reference link in chat points to a file that does not exist, you wrote the link; rewrite it to the actual filename.

## Skill shape test failed

`go test ./...` runs the `internal/skillcheck` package, which asserts:

- `.opencode/skills/omyaipc-maintenance/SKILL.md` exists.
- Frontmatter `name` equals `omyaipc-maintenance`.
- `description` is non-empty and contains at least one trigger keyword.
- `references/onboarding.md`, `references/member-lifecycle.md`, `references/safety.md`, and `references/troubleshooting.md` all exist.
- `cmd/publicscan .opencode/skills/omyaipc-maintenance` returns zero findings.

The failing test name tells you which assertion broke. Restore the missing file, fix the frontmatter, or rewrite the offending line, then re-run `go test ./...`.

## `cmd/publicscan .` complains about `.git/`

This is expected. The scanner walks the working tree as given, so `.git/` is in scope. The official check is `scripts/scan-all-commit-trees.sh`, which extracts each reachable commit into a temporary tree and scans only the committed contents. Use the script, not `cmd/publicscan .`, for the full history.

## The user wants something the roadmap explicitly disclaims

Two cases show up often:

- "Can you install member X for me?" Answer: this iteration cannot; point at the upstream install page and the official-source-first pattern in `references/onboarding.md`.
- "Can you give me a free token?" Answer: no. The README and `docs/roadmap.md` both state OMyAIPC does not provide or guarantee third-party model endpoints. Suggest the user pick their own provider and configure their own credentials.

In both cases, do not improvise a workaround. The honesty rule in the main `SKILL.md` is part of the skill.

## When nothing on this page matches

Re-read `references/safety.md`. If the symptom is "the user is asking me to do something risky," the fix is to refuse and quote the relevant rule. The scanner is the safety net, but a careful reply is the first line.