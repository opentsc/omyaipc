# Safety

This page is the single source for the safety envelope inside `.opencode/skills/omyaipc-maintenance/`. If a rule on this page and a default in another reference disagree, this page wins.

## The four non-negotiables

1. **Never store credentials.** API keys, OAuth tokens, refresh tokens, SSH private keys, browser cookies, and session files stay in the user's own tool configuration or in an environment variable. Never write them into this repo, into a chat transcript that gets logged, or into a private evidence root that will be shared.
2. **Never reveal the user's machine.** Real hostnames, usernames, private IPs, MAC addresses, and absolute file paths are out. Use `<placeholder>`, `<user>`, `<hostname>`, `<home>`, `<private-ip>`, or `env:<NAME>` references. The public scanner treats these as safe placeholders.
3. **Preview before confirm.** Any step that would write outside the repo must show its dry-run or plan output first. Do not run the destructive step until the user replies with an explicit yes.
4. **Confirm before the irreversible step.** Schema rewrites, manifest promotions, lock-file changes, OpenCode CLI lifecycle invocations, and any apply-like operation all require a fresh confirmation. Confirmations are not reusable across sessions.

## What "preview" looks like for the OpenCode CLI lifecycle

The only executable write path the public repo implements today consists of four separate commands: `go run ./cmd/omyaipc install [--version x.y.z]`, `go run ./cmd/omyaipc upgrade [--version x.y.z]`, `go run ./cmd/omyaipc rollback`, and `go run ./cmd/omyaipc uninstall`. A preview before any of these is a structured statement with six fields, shown in this order, before the user is asked for confirmation:

1. **Exact command** — the literal `go run ./cmd/omyaipc <subcommand>` line the user is about to run. Copy the line verbatim from `cmd/omyaipc/main.go` when there is any doubt.
2. **Selector** — what the preview displays in the selector slot. The preview shows one of two things and only two things: a `--version x.y.z` the user themselves typed (user-supplied), or the literal placeholder `latest` when the user omitted `--version`. The preview never pre-resolves `latest` to a real version, and never displays a digest. Anything else — a guessed version, a chosen exact version the user did not type, a digest — does not belong in the preview and must not be invented.
3. **Managed targets** — the full target paths: managed root `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode`, the activation link `$HOME/.local/bin/opencode`, the `current` binary under the managed root, the `previous` slot, and the `state.json` manifest. The preview names every path the operation could touch.
4. **Changes** — what the chosen subcommand will create, move, swap, or delete relative to the listed targets. `install` creates `current` and the activation link; `upgrade` moves `current` to `previous` and activates the newly verified release; `rollback` swaps `current` and `previous` after verifying both; `uninstall` removes the managed root and the managed activation link only.
5. **Rollback implications** — the symlink/swap path explained for the chosen subcommand: `install` requires the `previous` slot to be absent and creates no rollback history; `upgrade` overwrites the single previous slot (no multi-version history), so its only binary undo is one fresh `rollback`; `rollback` returns the system to that single `previous` binary; `uninstall` removes managed state, so a later recovery requires a new install.
6. **Preconditions** — what the binary checks once, before staging the release (not immediately before each write): Linux amd64, glibc, a non-root user, no installed OpenCode Desktop at `/opt/OpenCode/ai.opencode.desktop`, no active same-UID OpenCode process, and `$HOME/.local/bin/opencode` either absent or an OMyAIPC-managed activation symlink already pointing at the managed `current`. The binary also performs the install-specific residual checks (see "Install residual rejection" below). If any precondition is not satisfied, the binary rejects with `ErrSafety`; surface the failed precondition before asking for confirmation, and refuse to proceed past it.

The preview never pre-resolves `latest`, never shows a digest, and never invents a version the user did not supply. The actual resolution and digest verification happen against the live release metadata only during execution. The binary discloses them on stdout when the lifecycle finishes:

- `installed <v> sha256:<64hex>` — fresh install of version `<v>` whose upstream `opencode-linux-x64.tar.gz` carries the named digest.
- `upgraded <v> sha256:<64hex>` — upgrade to version `<v>` with the same digest disclosure.
- `rolled back to <v>` — `rollback` swaps the managed `current` and `previous` slots and reports the now-active version. No digest is reported on rollback because no new asset is fetched.
- `uninstalled` — `uninstall` removes the managed root and managed activation only. No version or digest is reported because nothing is fetched or staged.

The skill captures that stdout line verbatim and shows it back to the user; the stdout line is the **emitted success evidence** of a successful operation today. It is plain evidence and stays plain evidence. It is **never transformed by the user into a structured `install-receipt.json`, `install-lock.json`, or canonical-plan by hand**; structured artefacts are written only by the future receipt/lock writers (Phase 3 Go engine), and that work is not implemented today. There is no structured receipt, no install journal, and no install lock written by `cmd/omyaipc`.

After the lifecycle prints its line, the user verifies the new binary with `<new-path> --version` (which reports only the OpenCode version, e.g. `opencode <v>`, not a digest — the digest was already disclosed by the lifecycle's stdout line).

If the preview includes any value the user did not already volunteer (a real hash, a real IP, a real absolute path), replace it with a placeholder before the preview is shown.

### Install residual rejection

For `install`, the binary rejects any residual managed tree as `ErrSafety`. The install preview must list each rejected residual and the recovery path back to a clean state:

- Residual `current` (a previous managed binary at `${XDG_DATA_HOME:-$HOME/.local/share}/omyaipc/opencode/current/opencode`) — install rejects with `ErrSafety`. Recovery: run `go run ./cmd/omyaipc uninstall` from a state where the safety gate passes, or finish a pending upgrade with `go run ./cmd/omyaipc upgrade` / `rollback`. The skill does not delete the residual for the user.
- Residual `previous` (a stale binary left in the `previous` slot) — install rejects with `ErrSafety`. Recovery: a clean `uninstall` clears the whole managed root, including `previous`. The skill does not delete the residual for the user.
- Residual `state` (`state.json` left behind from a prior lifecycle) — install rejects with `ErrSafety`. Recovery: a clean `uninstall` removes the managed root and its `state.json`. The skill does not delete the residual for the user.
- Residual `activation` (`$HOME/.local/bin/opencode` that already exists and is not the OMyAIPC-managed current symlink) — install rejects with `ErrSafety`. Recovery: the user removes the foreign link themselves. The skill does not unlink on the user's behalf.

Each residual is a precondition the install preview names explicitly, alongside the safety-gate preconditions in field 6. The skill surfaces the rejected residual and the matching recovery step before asking for confirmation; it does not improvise cleanup on the user's behalf.

### OpenCode self-upgrade handoff

`install` and `upgrade` for the opencode member replace the very binary the user is running. The safety gate blocks the operation when the same user has an active OpenCode or OpenCode Desktop process, so asking the skill to "upgrade OpenCode" while OpenCode itself is running the skill will be refused. The handoff is explicit and OMyAIPC does not hand self-upgrade to upstream, to any other tool, or to any external Agent:

1. Quit OpenCode in its current terminal (`Ctrl+C` in its terminal, or `opencode exit` if it is running as a session host).
2. Open a fresh terminal whose `$PATH` resolves to the previously installed binary.
3. From that terminal, run `go run ./cmd/omyaipc upgrade [--version x.y.z]` after the user confirms the six-field preview. The binary prints `upgraded <v> sha256:<64hex>` on stdout on success; that stdout line is plain evidence and stays plain evidence (it is not a structured receipt).
4. Verify with `<new-path> --version` in the new terminal. `<new-path> --version` reports only the OpenCode version (e.g. `opencode <v>`); it does not echo the digest. The digest was already disclosed by step 3's stdout line.
5. Start a fresh OpenCode session in the new terminal so the new binary is the one being run.

The skill never assumes it can replace the binary that is currently executing it. Treating self-upgrade as in-session is a misread of the safety gate.

## What "preview" looks like for a desired-manifest change

- The exact command `go run ./cmd/schema-check manifest <staging copy>` to run, the staging path under `/tmp/`, and the full JSON of the proposed document echoed back to the user. The six `schema_version=1` document kinds the validator accepts are `catalog`, `manifest` (desired-manifest), `observed`, `plan` (canonical-plan), `receipt` (install-receipt), and `lock` (install-lock); a draft outside that list is rejected as `unknown schema kind`.
- The transient stdout output of that schema-check call (`valid schema=<kind> path=<path>`) so the user sees which rules the draft satisfies. The line is shown back to the user; it is not stored as a structured receipt by the validator.
- A one-paragraph plain-language summary: which member changed state, what trust level it now has, and what secret references are referenced (names only, never values).

## What "preview" looks like for installing a non-OpenCode member

For install or uninstall of any other registered member, the only executable path is the verified local runbook the user owns. The preview must show:

- The exact upstream command the user will be asked to run, quoted in full from the upstream documentation page (never copied into this repo).
- The user's confirmation that they trust the upstream source and have read its current terms.
- A note that this skill does not execute install steps on the user's behalf; the user runs them.
- For private evidence, the agreed-upon private evidence root path (`<placeholder>/evidence/<kind>/...`) where the user will record the resulting `observed-report.json` fragment. Never write observed-report data into the canonical root.

## What "confirm" looks like

Confirmation is a short, attributable message from the user in the same conversation:

- "Yes, run `go run ./cmd/omyaipc upgrade --version 1.2.3` as previewed."
- "No, hold off and pin the previous version instead."
- "Show me the precondition check one more time before I run it."

Anything ambiguous ("sure", "go ahead", "ok", "do it") is not enough. Ask the user to restate if the message is short.

## Placeholder cheat sheet

The public scanner accepts these forms as safe placeholders:

| Placeholder | Meaning |
|---|---|
| `<redacted>` | Any sensitive value |
| `<placeholder>`, `<unknown>`, `<none>`, `<null>` | Generic absent value |
| `<user>`, `<hostname>`, `<home>`, `<private-ip>`, `<machine>` | Specific identity placeholder |
| `example-user`, `fixture-host`, `example.invalid` | Synthetic value that obviously is not real |
| `env:<NAME>`, `keychain:<NAME>`, `secret:<NAME>` | Named reference for a secret; never the value |

The scanner rejects any `username` line followed by what looks like a real account name, a `hostname` line followed by a real host, IPv4 addresses of any class, and any absolute path under `/home/`, `/root/`, `/opt/`, `/mnt/`, `/media/`, `/volumes/`, `/run/user/`, `/srv/`, or `/data/`. Treat a match as a hard error and replace the offending value with a placeholder.

## Things this skill will refuse to do

- Save an `observed-report.json` inside the public repo. The `.gitignore` excludes it, and the scanner enforces the exclusion across all reachable commits.
- Edit `catalog.json` to add a new member ID. The catalog is frozen at ten.
- Add an inline shell field (`command`, `exec`, `script`, etc.) to any JSON document. The decoder rejects them at parse time.
- Promise a free model endpoint, free tokens, or any service-level guarantee about third-party model providers. The README and `docs/roadmap.md` explicitly disavow that.
- Provide an unattended or background-daemon workflow. Every state change in this iteration is user-initiated and user-confirmed.
- Run `cmd/omyaipc` with a subcommand outside the four supported by `main.go`. The binary rejects unknown commands; asking the skill to invent one is a tell that the skill content was not read.
- Run the OpenCode CLI lifecycle on a non-Linux host, as root, with OpenCode Desktop installed, with an active opencode process, or when `$HOME/.local/bin/opencode` is not an OMyAIPC-managed activation link. The binary's safety gate blocks these cases; do not try to bypass it. In particular, the skill does not propose uninstalling OpenCode Desktop, removing or relinking `$HOME/.local/bin/opencode`, killing the user's existing OpenCode process, or otherwise cleaning up the offending state on the user's behalf. The safety gate is a refusal, not a checklist the skill should silently satisfy.
- Edit the thin portable adapters in `.agents/skills/` or `.claude/skills/` independently of the canonical skill. Adapters mirror the frontmatter and point to the canonical path; the canonical file owns the content.
- Treat a credential, identity, host-fact, or absolute-path request as a private workstream to be handled in `security/`. No such directory exists in the public root, and none should be invented. Public credential and security questions route to `SECURITY.md` and the user's private evidence root, never to an undocumented in-repo `security/` path.

## What to do if the user pushes back

If the user asks you to skip preview, store a credential "just for this run," paste a real hostname, or run the lifecycle past the safety gate, refuse and quote this page. If they still insist, end the interaction and suggest they open an issue upstream instead of working around the safety rules.
