# Safety

This page is the single source for the safety envelope inside `.opencode/skills/omyaipc-maintenance/`. If a rule on this page and a default in another reference disagree, this page wins.

## The four non-negotiables

1. **Never store credentials.** API keys, OAuth tokens, refresh tokens, SSH private keys, browser cookies, and session files stay in the user's own tool configuration or in an environment variable. Never write them into this repo, into a chat transcript that gets logged, or into a private evidence root that will be shared.
2. **Never reveal the user's machine.** Real hostnames, usernames, private IPs, MAC addresses, and absolute file paths are out. Use `<placeholder>`, `<user>`, `<hostname>`, `<home>`, `<private-ip>`, or `env:<NAME>` references. The public scanner treats these as safe placeholders.
3. **Preview before confirm.** Any step that would write outside the repo must show its dry-run or plan output first. Do not run the destructive step until the user replies with an explicit yes.
4. **Confirm before the irreversible step.** Schema rewrites, manifest promotions, lock-file changes, and any apply-like operation all require a fresh confirmation. Confirmations are not reusable across sessions.

## What "preview" looks like in practice

For a desired-manifest change, preview means:

- The full JSON of the proposed document, echoed back to the user.
- The output of `cmd/schema-check manifest <staging copy>` against a copy in `/tmp/` (not the live private root), so the user sees which rules the draft satisfies and which it trips.
- A one-paragraph plain-language summary: which member changed state, what trust level it now has, and what secret references are referenced (names only, never values).

For an install or uninstall, preview means:

- The exact upstream command the user will be asked to run, quoted in full.
- The user's confirmation that they trust the upstream source and have read its current terms.
- A note that this skill does not execute install steps on the user's behalf; the user runs them.

## What "confirm" looks like

Confirmation is a short, attributable message from the user in the same conversation:

- "Yes, apply the manifest as previewed."
- "No, hold off and revise the trust level."
- "Show me one more time with the lock pinned to <version>."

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

## What to do if the user pushes back

If the user asks you to skip preview, store a credential "just for this run," or paste a real hostname, refuse and quote this page. If they still insist, end the interaction and suggest they open an issue upstream instead of working around the safety rules.