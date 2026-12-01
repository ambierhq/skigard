# Troubleshooting

Start with `skigard doctor` (checks the environment) and `skigard status` (summarises this home). Add `--json` to any command for details.

## `approve` says it needs a terminal, or refuses

`approve` reads the terminal device only: `/dev/tty` on Linux and macOS, the console (`CONIN$`) on Windows. It fails in CI, cron, containers without
`-it`, and when stdin is a pipe with no controlling terminal. Run it from an interactive terminal. It also refuses when it detects that it is
running inside an agent harness it can detect (for example Claude Code); open your own terminal window. This cannot be disabled. (Detection is best effort; see [the pseudo-terminal case](threat-model.md#the-pseudo-terminal-case).) The same goes for `add --force-install`, `config set mode|threshold`, `config set install_on_add true` and raising `max_file_size` above its 16 MiB default.

## A skill is installed globally and I only want it in a project

`add` installs into every detected harness by default. Remove that install with `skigard uninstall NAME` (the approval and the lock entry stay), then put it where you want it: `skigard install NAME --scope project --project DIR`. For the next time, use `skigard add SOURCE --no-install` or set the default once with `skigard config set install_on_add false` (allowed anywhere, including in an agent; `config set install_on_add true` puts it back and needs your terminal). Note that `skigard install --plugin NAME` without `--scope project` still installs the whole group into every harness. See [project installs](project-installs.md).

## `sync` installed everything

Plain `skigard sync` installs **every** approved skill at user scope into the default harnesses. That is its job on a fresh clone of your home (the install records in `state/` are git-ignored), and it also installs skills you had only put in one project. To refresh installs that already exist and create nothing, run `skigard sync --installed` instead. To undo it, `skigard uninstall NAME` for each skill you did not want globally, then `skigard install NAME --scope project --project DIR` where it belongs.

## `add` left the skill in quarantine

When `add` holds a skill back it exits 1 (policy), so scripts notice that nothing was installed; `--quarantine-only` exits 0. In `auto` mode the skill scored below the threshold (default 7), or hit a hard stop (scanner `block`, reviewer `fail`). In `strict` mode, or with no terminal or inside an agent, `add` never installs by itself.
The output lists the reasons and the commands to continue: read it, `skigard review NAME` if you want a second opinion, then `skigard approve NAME` in your own terminal (with `--override --reason "..."` for a hard stop) and `skigard install NAME`.
Inside an agent, `--mode` and `--threshold` can only be stricter than your stored setting; change the setting yourself with `skigard config set`.

## `verify --require-human` fails

At least one approval was written by `add`, `update` or `adopt` in `auto` mode, or by `--force-install`. `skigard list` shows each skill's mode. Re-approve it with `skigard approve`, or drop `--require-human`. Approvals recorded as `human` or `local` pass.

## A skill I trust is blocked

The scanner matches text, not intent: a skill that mentions `~/.ssh`, `curl | sh` or "ignore previous instructions" looks like one that does it.
Read the skill and the finding (`skigard scan NAME`), then `skigard approve NAME --override --reason "..."`. For repeated `medium` or `low` noise from a source you trust, a human can use `skigard allow add SOURCE RULE... --reason "..."` instead (never for `high` or `critical`). Details in
[writing safe skills](writing-safe-skills.md).

## `install` refuses with a hash mismatch

The approved copy in `skills/<name>` no longer matches the lock. Something edited it (`skills/` is read-only, so that took a `chmod` or a tool that ignores permissions), or a sync tool rewrote line endings. Run `skigard verify` to see what
changed. Restore the files from your home repository (`git checkout -- skills/NAME`), or re-add and re-approve the skill.

## `verify` says `skills/NAME is writable`

The skill was approved before approved skills were made read-only, so nothing stops an in-place edit (which would be live in every install, unreviewed). It is a warning, not drift: the hash still matches. Run `skigard lock protect` to make
approved skills read-only (permissions only; content, hashes and the lock are untouched), and use `skigard edit NAME` for future changes. `verify --strict` treats the warning as a failure until you do.

## `verify` warns that an install "was installed from an older approved version"

A skill changed (`update`, `adopt`, `merge` then `approve`) and the install records still hold the old hash. Symlink installs already show the new version; copy installs (always on Windows, and project scope) do not. Run `skigard sync --installed`, which refreshes the installs skigard recorded, user or project scope (plain `sync` would also install every approved skill you never installed); for a project copy you can also repeat `skigard install NAME --scope project --project DIR --force`, which keeps a backup.

## `adopt` says "no changes", or `edit` left a working copy

`adopt` found the working copy identical to the approved version and left it open. Edit the files in `quarantine/NAME` (the path `edit` printed), or discard it with `skigard reject NAME`. While it is open, `approve`, `review` and `update` refuse to touch the skill.

## `update` or `merge` says I have local changes

The skill is a local fork, so a changed upstream goes to quarantine and is never auto-approved over your edits. `skigard diff NAME` shows your copy against the new upstream; `skigard merge NAME --pick` or `--with HARNESS` brings the changes into your copy; `skigard approve NAME` takes upstream wholesale and drops your edits. If `merge --with` fails with `the merge output was invalid`, nothing was staged; try again, reword `--note`, or use `--pick`. See [customizing a skill](customizing-skills.md).

## `verify` says `marketplace/ is missing`

`settings.marketplace` is on, so `verify` requires `marketplace/`. Run `skigard marketplace build`, or turn it off with `skigard config set marketplace false` (`marketplace/` is optional and only needed to publish plugins).

## Deleting the home fails with permission denied

Approved skills are read-only. Run `chmod -R u+w SKIGARD_HOME/skills` first, then delete.

## `verify` reports an exec-bit change

A file gained or lost its execute bit since approval (same bytes, different mode). On Linux and macOS this is reported as drift on purpose. On Windows the
exec set is "not applicable". See [lockfile](lockfile.md#content-hash-and-exec-set).

## `lock upgrade` says the hash does not match

It only upgrades an entry when the old version 1 hash of `skills/<name>` still equals the locked one. If it does not, the files changed since approval (nothing is
modified). A skill with executable scripts can only be upgraded on Linux or macOS. Re-fetch and re-approve if you cannot restore the original.

## A skill is approved but my agent does not see it

- `skigard detect` must list the agent as `installed` or `configured`.
- Only **verified** harnesses are installed to by default. For others use `skigard install NAME --to ID --include-unverified`, and send a PR
  confirming the path ([harnesses](harnesses.md)).
- Windows installs are copies; run `skigard sync --installed` after approving a new version.
- If you added it with `--no-install` or `install_on_add false`, nothing was installed yet: run `skigard install NAME` (or `--scope project --project DIR`).
- Restart the agent. Most read skills at start-up.

## Review failed or is unavailable

- `skigard review --list` shows harnesses that can review headlessly and are installed.
- Without an OS sandbox, a verified template only runs with `--allow-policy-only` ([review](review.md#what-the-reviewer-sees-and-cannot-do)).
- On Windows automated review is disabled; use `--manual` and `skigard review record`.
- A default review that fails to run (`review did not run: ...`) holds the skill back in `auto` mode. Fix the harness, pick another with `skigard config set review_harness ID`, or turn reviews off with `skigard config set auto_review false`. With no verified reviewer installed the review is skipped quietly.
- Scan, approve, lock and verify work without any agent.

## `add` fails to fetch

- GitHub only, over HTTPS, with redirects limited to GitHub hosts. Check the ref (`github:owner/repo/path@ref`). For a private repository or a rate limit, set `GITHUB_TOKEN` (or `GH_TOKEN`), or clone it yourself and `skigard add ./path`.
- HTTP proxies are not used (the address check would otherwise be bypassed), so environments that require one cannot fetch from GitHub; clone the skill yourself and `skigard add ./path`. Private or loopback addresses are refused after DNS resolution.
- A local source that contains symlinks or junctions is refused.

## Another skigard process is using the home

Mutating commands take a lock on `state/.lock` and wait up to ten seconds. If a previous run crashed, the OS releases the lock; just rerun.
If it persists, make sure no sync tool is holding the home open.

## Exit codes

`0` ok, `1` policy, drift or findings, `2` usage or error, `3` cancelled, `4` incomplete scan coverage ([commands](commands.md#exit-codes)).

## Still stuck

Ask in [GitHub Discussions](https://github.com/ambierhq/skigard/discussions) or open an [issue](https://github.com/ambierhq/skigard/issues/new/choose).
For security problems follow [SECURITY.md](../SECURITY.md); do not open a public issue.
