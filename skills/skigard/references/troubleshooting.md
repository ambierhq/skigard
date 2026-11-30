# Troubleshooting

Start with `skigard doctor`, `skigard status`, then `skigard verify`. Add `--json` for detail.

| Symptom | Cause | Fix |
|---|---|---|
| `add` exits 1, skill in quarantine | Below threshold, hard stop, strict mode, or review did not run | Read the reasons. See [approve-and-review.md](approve-and-review.md) |
| `approve needs a terminal` / refused | Run from an agent, CI or a pipe | User runs it in their own terminal |
| Scanner BLOCK on a skill the user trusts | Rules match text, so a skill that only describes a risk can trip them | `scan NAME --all`, read it, then user: `approve NAME --override --reason "..."` |
| Review did not run | No usable harness or sandbox | `skigard review --list`; `--manual`; `--allow-policy-only` if the user accepts it |
| `install` hash mismatch | `skills/NAME` was changed | `skigard verify`; restore from git (`git checkout -- skills/NAME`) or re-add and re-approve |
| `verify`: `skills/NAME is writable` | Approved before read-only existed | `skigard lock protect` |
| `verify`: install from an older approved version | Copies did not follow an update | `skigard sync --installed` (any recorded install); `install --force` (project scope, keeps a backup) |
| Skill installed everywhere, user wanted one project | `add` installs into every harness unless told not to | `skigard uninstall NAME`, then `install NAME --scope project --project DIR`; next time `add --no-install` |
| `sync` installed everything | Plain `sync` installs every approved skill at user scope | `skigard uninstall NAME` for what should stay project-only; use `sync --installed` to refresh only |
| `verify --require-human` fails | An approval has `mode` auto or forced | `skigard list`; user re-approves with `approve`, or drops the flag |
| `update` says local changes | Skill is a fork | See [edit-and-fork.md](edit-and-fork.md) |
| `adopt`: no changes | Working copy equals approved | Edit `quarantine/NAME`, or `reject NAME` |
| `add`: name already approved | | `--force` or `--name NEW` |
| Skill not seen by an agent | Harness not detected or unverified | `skigard detect --all`; `install NAME --to ID --include-unverified` (ask first) |

More: `docs/troubleshooting.md`, `docs/faq.md`.
