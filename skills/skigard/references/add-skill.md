# Add a skill

Before adding, check `skigard config get`. If `auto_review` is on or `--review` is requested, explain that the skill contents may be sent to a reviewer model provider and obtain the user's consent for this add. This applies to local and private skills too. Without consent, use `--quarantine-only` to fetch and scan without review, or stop; do not change review settings without asking.

```sh
skigard add SOURCE
```

`SOURCE`: `github:owner/repo[/path][@ref]`, `owner/repo`, a github.com URL, or a local path.

| Goal | Command |
|---|---|
| One skill from a repo with many | `skigard add owner/repo --skill NAME` |
| Every skill in a repo | `skigard add owner/repo --all` |
| Fetch and scan only, install nothing | `skigard add SOURCE --quarantine-only` |
| Approve but install into no agent | `skigard add SOURCE --no-install` |
| Make that the default for every add | `skigard config set install_on_add false` |
| Store under another name | `skigard add SOURCE --name NEW` |
| Only some agents | `skigard add SOURCE --to claude-code,pi` |
| Copy files instead of symlinking | `skigard add SOURCE --copy` |
| Stricter than the setting (allowed in an agent) | `skigard add SOURCE --mode strict` |
| Replace a name already approved | `skigard add SOURCE --force` |

## Read the result

- **Installed** (`mode = auto`): score met the threshold, no hard stop. Done.
- **Approved, not installed** (`--no-install` or `install_on_add` false): `approved`, exit 0. Nothing reached an agent. Install it where it belongs with `skigard install NAME` or `skigard install NAME --scope project --project DIR` (see [project-and-plugins.md](project-and-plugins.md)).
- **Held in quarantine** (exit 1): score too low, scanner `block`, reviewer `fail`, or `strict` mode. The output gives the reasons. Show them to the user and go to [approve-and-review.md](approve-and-review.md).

Check the state any time: `skigard list`, `skigard status`, `skigard show NAME`.

## Notes

- An agent cannot lower the user's threshold or switch to a weaker mode. It may pass `--no-install` and run `config set install_on_add false`; putting it back to `true` is human-only.
- `auto_review` sends the skill to a model provider. It is on by default; do not turn it off or on without asking, and get consent before an add that would review.
- Before adding from an unknown source, `skigard add SOURCE --quarantine-only` then `skigard scan NAME --all` lets the user look first.
