# Maintain skills

| Task | Command |
|---|---|
| See everything | `skigard list`, `skigard status` |
| Check for drift | `skigard verify` (`--strict`, `--require-human`) |
| Check the environment | `skigard doctor` |
| Context cost of approved skills | `skigard stats --tokens` |
| Check upstream for all skills | `skigard update` |
| Check one skill | `skigard update NAME` |
| Install approved skills everywhere | `skigard sync` |
| Remove from agents, keep approved | `skigard uninstall NAME` |
| Remove an install the user changed | `skigard uninstall NAME --force` |
| Discard a held skill | `skigard reject NAME` |

## Update

`update` re-fetches. A changed skill goes to quarantine and is installed or held by the same mode and threshold as `add`. The old approved version stays live until then. Read `skigard diff NAME` before the user approves.

## Second machine

Keep the home in a private git repo (`skigard init --git`, then commit `skigard.lock` and `skills/`). On the other machine clone it to `~/.config/skigard` and run `skigard sync`. Run `skigard verify` to confirm the hashes match.

## Other agents

`skigard detect --all` lists known agents. `skigard install NAME --to ID` targets some. Unverified harness paths need `--include-unverified`: ask the user.

## Migrate

From an skm repository: `skigard migrate`.
