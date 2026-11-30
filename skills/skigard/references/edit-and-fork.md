# Edit an approved skill (local fork)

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
