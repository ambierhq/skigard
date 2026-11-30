# The bundled skigard skill

`skigard init` on a new home also installs a skill called `skigard`. It teaches your agents how to use skigard: adding and approving skills, writing your own, editing a fork, updating, project installs and fixing a held-back skill. It also tells them what they must leave to you (`approve`, `--force-install`, `config set mode|threshold`, `allow`).

Source: [`skills/skigard`](../skills/skigard). It is one short `SKILL.md` that points to a file per task under `references/`.

## How it is installed

The skill is not copied in quietly. It goes through the same pipeline as any `add`:

1. It is written to a private temporary directory under the home and added to quarantine, then scanned and scored.
2. The stored mode and threshold decide. In `auto` mode (the default) a score at or above the threshold installs it, recorded in the lock as `mode = "auto"`. In `strict` mode it waits in quarantine for `skigard approve skigard`.
3. It is installed into the detected, verified agent harnesses, like any other skill. With `settings.install_on_add` off it is approved and installed nowhere: run `skigard install skigard`.

Differences from a normal `add`:

- **No review.** The advisory review is skipped, so `init` never sends anything to a model provider.
- **Fresh homes only.** It runs when `init` creates the home. Running `init` again on an existing home never reinstalls it, so a skill you removed stays removed.
- **No harness, no install.** If no agent harness is detected, `init` says so and installs nothing. Install it later with `skigard add github:ambierhq/skigard/skills/skigard`.
- **Never forced and never prompts.** It cannot be installed below your threshold.

The lock records the source as `local`, because the files come from the binary, not from GitHub. A new release ships a newer skill; to take it, run `skigard add github:ambierhq/skigard/skills/skigard --force`.

## Opt out

```sh
skigard init --no-skills
```

Use this if you run `skigard verify --require-human` in CI: an auto-approved skill fails that check, and the bundled skill is one. Remove an installed copy with `skigard uninstall skigard`.

## What is in it

| File | Use case |
|---|---|
| `SKILL.md` | the rules for agents and a table that picks a file |
| `references/add-skill.md` | add from GitHub or a path, install, read the result |
| `references/create-local-skill.md` | write, add and change a skill of your own |
| `references/approve-and-review.md` | what an agent may do and what you do |
| `references/edit-and-fork.md` | edit an approved skill, merge upstream changes |
| `references/maintain.md` | update, sync, uninstall, verify, a second machine |
| `references/project-and-plugins.md` | project installs and plugin groups |
| `references/troubleshooting.md` | symptom, cause, fix |
