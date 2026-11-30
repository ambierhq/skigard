# Install a skill only into one project

By default `add` approves a skill and installs it into every detected, verified harness, for your whole user account. Some skills belong to one repository: a browser driver for the web app, a deploy checklist, a domain glossary. This page keeps a skill out of the global agent directories and puts it only in the project that needs it.

The two pieces are a setting (or one flag) that stops `add` from installing, and `install --scope project`, which copies the approved skill into that project's harness directories.

## 1. Stop `add` from installing (once)

```sh
skigard config set install_on_add false      # allowed anywhere; setting it back to true is human-only
```

Or per skill, without changing the setting:

```sh
skigard add github:microsoft/playwright-cli --skill playwright-cli --no-install
```

Both run the normal pipeline: fetch, scan, score, review, and the stored mode and threshold decide. The difference is the last step. `--no-install` approves the skill into `~/.config/skigard/skills/` and the lock and prints `approved` (exit 0), but installs into no harness; in `strict` mode it still waits for your `approve` first, like any `add`. `install_on_add false` makes every `add` behave that way; `config get install_on_add` prints the current value.

`install_on_add` is a convenience default, not a security boundary. Setting it to `false` is allowed anywhere, including in an agent; setting it to `true` needs your terminal and is refused inside a detected agent, because it widens what an agent's later `add` installs. `skigard install` stays available to agents for approved skills. There is deliberately no `--install` flag to override the setting for one run: use `--no-install` or the setting, and `install` when you actually want the skill somewhere.

## 2. Group it (optional)

```sh
skigard plugin create web-development
skigard plugin add web-development playwright-cli
```

A [plugin](concepts.md#plugins-and-the-marketplace) is a named group of approved skills; it saves typing and lets you publish the group later. It does **not** limit where the skills go: `skigard install --plugin web-development` without `--scope project` installs the group into every harness, exactly like `skigard install playwright-cli`. The scope is on the `install`, not on the plugin. `marketplace/` is unrelated to this; it only exists to publish plugins.

## 3. Install into the project

```sh
skigard install --plugin web-development --scope project --project ~/code/my-app
# or one skill: skigard install playwright-cli --scope project --project ~/code/my-app
skigard verify
```

Project installs are copies, not symlinks, in the project's harness directories (`.claude/skills`, `.agents/skills`, and the equivalent for other detected harnesses). They are recorded in `state/` with their scope, so `uninstall` and `verify` know about them. Because they are copies they do not follow later changes: to refresh one, repeat the `install` with `--force` (the old copy is kept next to it as `NAME.skigard-backup-*`; delete it once you have checked the result). Commit the project's `.claude/skills` or `.agents/skills` directory if your team should get the skill with the repository.

## Already installed globally?

Remove the install, keep the approval:

```sh
skigard uninstall playwright-cli
skigard install playwright-cli --scope project --project ~/code/my-app
```

`uninstall` only removes what skigard installed into the harnesses; `skills/`, the lock entry, the plugins and the approval record stay. Nothing needs re-scanning or re-approving.

## What `sync` does, and does not

`skigard sync --installed` refreshes only skills that already have an install record (same path, same mode, same scope): it writes new hash records after an approval and updates copy installs. It creates no new installs, so a skill you keep in one project stays there. It takes none of `--to`, `--scope`, `--project`, `--copy` or `--include-unverified`.

Plain `skigard sync` is a different job: it installs **every** approved skill at user scope into the default harnesses. That is what a new machine needs after cloning the home, because the install records in `state/` are git-ignored, so a fresh clone has none. It also installs skills you had only put in one project globally, so on a machine where you keep skills scoped, use `sync --installed`.

## Where to go next

- [Concepts](concepts.md#install): approval and installation as separate steps, and the settings list.
- [Customizing a skill](customizing-skills.md): the same flow for a fork you edit.
- [Plugins and the marketplace](concepts.md#plugins-and-the-marketplace).
- [Troubleshooting](troubleshooting.md#a-skill-is-installed-globally-and-i-only-want-it-in-a-project).
