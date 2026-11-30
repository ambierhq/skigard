# Projects and plugins

A skill is installed per user by default. To put one only in one repo, use project scope and keep `add` from installing it globally. To handle several together, group them in a plugin.

## Keep a skill out of the global directories

```sh
skigard add SOURCE --no-install               # approve, install nothing
skigard config set install_on_add false       # or: every later add approves only
skigard install NAME --scope project --project ~/code/app
```

With `install_on_add` on (the default), `add SOURCE --scope project --project DIR` installs straight into that project and nowhere else. `--no-install` cannot be combined with `--scope`, `--project`, `--to`, `--copy`, `--include-unverified` or `--force-install`.

`install_on_add false` is allowed in an agent; `config set install_on_add true` is human-only. Already installed globally? `skigard uninstall NAME` removes the install and keeps the approval.

## Project scope

```sh
skigard install NAME --scope project --project ~/code/app
skigard add SOURCE --scope project --project ~/code/app
```

Files are copied into the project's agent directories (`.claude/skills`, `.agents/skills`). They do not follow later updates. Refresh: repeat `install` with `--force`. The old copy is kept as `NAME.skigard-backup-*`; delete it after checking.

## Plugins

```sh
skigard plugin create web-dev --description "browser testing"
skigard plugin add web-dev playwright-cli hello-skill
skigard plugin show web-dev
skigard install --plugin web-dev --scope project --project ~/code/app
skigard plugin remove web-dev hello-skill
skigard plugin delete web-dev
```

Skills in a plugin must already be approved. A plugin groups skills; it does not limit where they go, so `install --plugin NAME` without `--scope project` still installs into every harness.

## Publish (optional)

```sh
skigard config set marketplace true    # keep a Claude/OMP marketplace in sync
skigard marketplace build
skigard marketplace check
```

## CI

`skigard init-ci` writes a GitHub workflow that runs `skigard verify`. Add `--require-human` there to fail on any auto-approved skill.
