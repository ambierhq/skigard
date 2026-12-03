# Maintain skills

| Task | Command |
|---|---|
| See everything | `skigard list`, `skigard status` |
| Check for drift | `skigard verify` (`--strict`, `--require-human`) |
| Check the environment | `skigard doctor` |
| Context cost of approved skills | `skigard stats --tokens` |
| Check upstream for all skills | `skigard update` |
| Check one skill | `skigard update NAME` |
| Install approved skills everywhere | `skigard sync` (installs every approved skill at user scope) |
| Refresh installs that already exist | `skigard sync --installed` (creates none) |
| Remove from agents, keep approved | `skigard uninstall NAME` |
| Remove an install the user changed | `skigard uninstall NAME --force` |
| Discard a held skill | `skigard reject NAME` |

## Update

`update` re-fetches. A changed skill goes to quarantine and is installed or held by the same mode and threshold as `add`. The old approved version stays live until then. Read `skigard diff NAME` before the user approves.

Before updating, check `skigard config get`. If `auto_review` is on or `--review` is requested, explain that changed skill contents may be sent to a reviewer model provider and obtain the user's consent for the update. A bulk update may send multiple skills. Without consent, do not run the update or change review settings without asking.

## Second machine

Keep the home in a private git repo (`skigard init --git`, then commit `skigard.lock` and `skills/`). On the other machine clone it to `~/.config/skigard` and run `skigard sync`: install records are git-ignored, so a fresh clone has none and plain `sync` installs every approved skill at user scope. It also installs skills the user had kept in one project only; `sync --installed` refreshes existing installs and creates nothing. Run `skigard verify` to confirm the hashes match.

## Other agents

`skigard detect --all` lists known agents. `skigard install NAME --to ID` targets some. Unverified harness paths need `--include-unverified`: ask the user.

## Migrate

From an skm repository: `skigard migrate`.
