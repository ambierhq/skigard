# Projects and plugins

A skill is installed per user by default. To put one only in one repo, use project scope. To handle several together, group them in a plugin.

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

Skills in a plugin must already be approved.

## Publish (optional)

```sh
skigard config set marketplace true    # keep a Claude/OMP marketplace in sync
skigard marketplace build
skigard marketplace check
```

## CI

`skigard init-ci` writes a GitHub workflow that runs `skigard verify`. Add `--require-human` there to fail on any auto-approved skill.
