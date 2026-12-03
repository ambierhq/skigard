# Edit a skill (local fork)

## Edit before first approval

For an unapproved skill already in quarantine, edit its files under the skigard home's `quarantine/NAME`, then run:

```sh
skigard adopt NAME         # re-stage, scan, review per settings, score and decide
```

This keeps a remote skill's source and original upstream hash, invalidates the old review, and runs the normal auto-approval policy; it does not install. `auto_review` or `--review` sends the skill to a model provider, so ask the user before invoking adopt if either will request a review. If the policy holds it, the user can run `skigard approve NAME`. Do not re-add from upstream to apply local edits: that replaces them. For an update of an already approved skill, use the approved-skill workflow below instead.

## Edit an approved skill

Before `adopt`, check `skigard config get` and obtain the user's consent if `auto_review` or `--review` would send the skill to a model provider. Do not change review settings without asking.

Never edit `~/.config/skigard/skills/NAME`. Installs are symlinks into it, so an unreviewed change would be live everywhere, and the lock hash would no longer match.

```sh
skigard edit NAME          # working copy in quarantine; prints the path
# change the files there
skigard diff NAME          # your edit against the approved version
skigard adopt NAME         # scan and score; auto mode approves if above threshold
skigard sync --installed   # refresh install records (plain sync installs every approved skill globally)
```

If `adopt` holds it: the user runs `skigard approve NAME`. It is then recorded as `mode = local` with an `upstream_hash`.

`skigard reject NAME` discards the working copy. `adopt` says "no changes" when nothing differs.

## When upstream changes

Before `update`, check `auto_review` and obtain consent if a review would send skill contents to a model provider.

```sh
skigard update NAME        # new upstream goes to quarantine, never approved over your edits
skigard diff NAME          # your copy against new upstream
skigard merge NAME --with claude-code --note "keep my command changes"
skigard approve NAME       # human; a merge result is never auto-approved
```

- `merge --with HARNESS` runs a confined agent (ids: `claude-code`, `pi`, `omp`). Allowed for you.
- `merge --pick` (hunk by hunk) is human-only.
- `skigard approve NAME` without merging takes upstream wholesale and drops the user's edits. Ask first.

Walkthrough: `docs/customizing-skills.md` in the skigard repository.
