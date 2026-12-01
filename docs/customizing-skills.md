# Customizing a skill

You approved a skill and want it to behave differently: a different command, a house rule, a trimmed section. Do not edit `skills/NAME` in place. Installs are symlinks into it, so an unreviewed edit is live in every agent at once, and the pristine approved version is gone, so there is nothing left to review the edit against. `skills/` is read-only after approval for the same reason (a deterrent, not a security boundary; the lock hash is the control).

Instead: edit a working copy, adopt it, and keep it as a **local fork** that skigard tracks against its upstream. This page walks one example end to end. Terms are in [concepts](concepts.md#keeping-your-local-changes).

The example: Microsoft's `playwright-cli` skill tells the agent to run `npx playwright ...`. Your project runs Playwright through [mise](https://mise.jdx.dev), so you want `mise exec -- playwright ...` instead, in one project only.

## 1. Add the skill

```sh
skigard add github:microsoft/playwright-cli --skill playwright-cli --no-install
```

Approve it as usual (automatically if it clears your threshold, otherwise with `skigard approve playwright-cli` in a terminal). The lock records `mode = "auto"` or `"human"`.

`--no-install` approves the skill but installs it into no harness, which is what you want here: the fork only goes where you put it in step 4. `skigard config set install_on_add false` makes that the default for every `add` (`skigard config set install_on_add true` puts it back, and that one needs your terminal).

## 2. Edit a working copy

```sh
skigard edit playwright-cli
```

This copies the approved skill into `quarantine/playwright-cli` and prints the path. `skills/`, the lock and your installs are untouched, so the approved version stays live. Change the files with your editor (skigard never starts one and never runs anything from a skill):

```sh
perl -pi -e 's/npx playwright/mise exec -- playwright/' ~/.config/skigard/quarantine/playwright-cli/SKILL.md
skigard diff playwright-cli        # your edit against the approved version
```

While the working copy is open, `list`, `status` and `show` call it `editing`; `approve`, `review` and `update` refuse to touch it, and `skigard reject playwright-cli` discards it.

## 3. Adopt it

```sh
skigard adopt playwright-cli
```

`adopt` hashes, scans and scores the edit, then decides exactly like `add` (same mode, threshold and `auto_review`; `--mode`, `--threshold`, `--review` override them, and an agent cannot weaken them):

- `auto` mode, score at or above the threshold, no hard stop, any required review done: approved at once, recorded as `mode = "auto"`.
- `strict` mode, a lower score, a hard stop, or a review that did not run: the edit stays in quarantine with the reasons. Run `skigard approve playwright-cli` in a real terminal; the approval screen shows the diff against the approved version and the lock records `mode = "local"`.

Either way the lock entry gains an `upstream_hash`, the content hash of the upstream you forked from. (A skill you added from a local directory is different; see [Skills from a local directory](#skills-from-a-local-directory).) After `adopt` (or `approve`), run `skigard sync --installed`: symlink installs already show the new version, and it refreshes the install records (until then `verify` warns) and updates copies, without creating installs you never asked for. Plain `skigard sync` would install every approved skill at user scope, including this fork. `approve` itself never installs anything.

"no changes" means the working copy is identical to the approved version; it stays open.

## 4. Group it and install it into one project

A [plugin](concepts.md#plugins-and-the-marketplace) is a named group of approved skills. Installing a plugin into a project puts the forked skill only where you want it:

```sh
skigard plugin create web-development
skigard plugin add web-development playwright-cli
skigard install --plugin web-development --scope project --project ~/code/my-app
skigard verify
```

A plugin groups skills; it does not limit where they go, so `skigard install --plugin web-development` without `--scope project` installs the group into every detected harness. That is why step 1 used `--no-install`: the fork is approved but nowhere yet, and this `install` is the only thing that puts it in `~/code/my-app`. If you already installed it globally, remove that with `skigard uninstall playwright-cli` (the approval stays). Full page: [install a skill only into one project](project-installs.md).

Project installs are copies in the project's harness directories (`.claude/skills`, `.agents/skills`), so they do not follow later changes. To refresh them, repeat the `install` with `--force` (the old copy is kept next to it as `NAME.skigard-backup-*`; delete it once you have checked the result). `marketplace/` is not needed for this; it only exists to publish plugins (`skigard marketplace build`, or `skigard config set marketplace true` to keep it in sync).

## 5. When upstream changes

```sh
skigard update playwright-cli
```

`update` compares upstream with the `upstream_hash` you forked from, not with your copy, so your edits are never mistaken for an upstream change. If nothing changed it says `up to date (local fork)`. If upstream changed, the new version goes to quarantine and is **never auto-approved over your edits**, even in `auto` mode; your approved copy stays installed.

```sh
skigard diff playwright-cli        # your copy against the new upstream
```

Bring the new upstream changes into your copy with `merge`:

```sh
skigard merge playwright-cli --with claude-code --note "use mise exec -- playwright"
# or hunk by hunk, yourself (nothing leaves your machine):
skigard merge playwright-cli --pick
```

- `--pick` shows each hunk in your terminal; the default for every hunk is to keep yours. Humans only: refused inside a detected agent.
- `--with HARNESS` has a verified reviewer-template harness (`claude-code`, `pi`, `omp`) do the merge, confined like a reviewer: tools and MCP off, empty working directory, scrubbed environment, an OS sandbox where one works (`--allow-policy-only` as for [review](review.md)). It sees your copy, the new upstream and your `--note`, which **sends them to that harness's model provider**. Its answer is untrusted: a strict parser accepts only a complete, well-formed tree, and anything else stages nothing.

Either way only quarantine changes. The merged result is scanned and scored like any skill, and then a human approves it:

```sh
skigard diff playwright-cli        # now: your current copy against the merged result. Read it.
skigard review playwright-cli      # optional second opinion
skigard approve playwright-cli     # human, real terminal; recorded as mode = "local", upstream_hash = the new upstream
```

Merge results are never auto-approved, in any mode, and `adopt` will not approve one either. Merging compares two versions (yours and the new upstream; no stored base), so read the diff. `skigard reject playwright-cli` drops a merge you do not like, and `skigard update playwright-cli` fetches upstream again.

## Renaming a skill

```sh
skigard rename playwright-cli browser
```

`rename` gives an approved skill a new name without fetching, scanning or approving anything: the content hash, the
approval record (who, when, mode, score), the scan and review verdicts and any `upstream_hash` are carried over
unchanged. It moves `skills/OLD` and `reviews/OLD/` (and rewrites the lock's `record` path), renames every install
skigard recorded (symlinks are relinked to `skills/NEW`, copies are moved, user and project scope), replaces the name
in every plugin and rebuilds `marketplace/` when `settings.marketplace` is on. The rebuild comes after the lock is written,
so if it fails the rename stands and a warning says so; run `skigard marketplace build` (`verify` reports the drift).

- It refuses before changing anything when `OLD` does not match its pinned hash (run `skigard verify`), when `OLD` has
  something in quarantine (an `edit` working copy or a staged update: `adopt`, `approve` or `reject` it first), when
  `NEW` is already approved or in quarantine, or when a path called `NEW` already exists next to one of the installs
  (an unmanaged skill would be clobbered).
- An install skigard no longer owns is left alone with a warning: a link that points somewhere else than `skills/OLD`,
  or a copy that was changed after install. A recorded project that no longer exists is a warning too.
- The directories and links move first and the lock is written last; if a step fails before the lock is written, what
  was done is undone and the error says so. A failed marketplace rebuild after that is only a warning. If something interrupts it anyway, `skigard verify` reports the half-done state.
- `SKILL.md` is not rewritten (that would change the hash), so agents still see the skill under the `name:` in its
  frontmatter, and `rename` says so. To change that too, run `skigard edit NEW`, change `name:`, then
  `skigard adopt NEW`. Until you do, an upstream update of a renamed skill cannot be approved as is, because `approve`
  requires the frontmatter name to match the skill's name.

`rename` is refused inside a detected agent because it moves live installs. It needs no confirmation prompt.

## What an agent can and cannot do here

| Step | In a detected agent |
|---|---|
| `edit`, `diff`, `merge --with`, `lock protect` | allowed; they only change quarantine or file permissions |
| `adopt` | allowed, and it follows the same gates as `add`: it can approve an edit that clears your threshold (recorded `mode = "auto"`), never weaker than your stored mode and threshold |
| `merge --pick`, `approve` | refused: human terminal only |
| `rename` | refused in a detected agent (it moves live installs); no prompt otherwise |
| `add --no-install`, `config set install_on_add false` | allowed: they install nothing |
| `config set install_on_add true` | refused: it widens what an agent's later `add` installs |
| `config set max_file_size` | lowering is allowed; raising it, even back to the 16 MiB default, is refused as a human step |
| a merge result | never auto-approved; only `approve` installs it |

If that auto path is more than you want, set `mode` to `strict`: then `adopt` always leaves the edit for you. `verify --require-human` accepts `local` approvals (a person approved those bytes) and fails on `auto` and `forced` ones. See the [threat model](threat-model.md).

## If you already edited in place

If you changed `skills/NAME` after a `chmod`, `verify` fails and `skigard adopt NAME` stages that edit instead. `adopt` re-fetches the original upstream at the locked commit and keeps it as the comparison only if it hashes to the approved baseline; otherwise the approval screen says no comparison is available and you read the files yourself. A skill added from a local directory has no upstream to re-fetch, so its in-place edit always has no comparison (entries from older versions that still record the absolute path are re-read from it).

## Editing a skill before its first approval

You can edit an unapproved skill directly in `quarantine/NAME`, then run `skigard adopt NAME --review`. Adopt safely re-stages the current files, clears the previous review, and runs the same scan, review and scoring policy as an edit of an approved skill. In auto mode it approves qualifying content but does not install it; otherwise it remains in quarantine for human approval. For a remote source, the original fetched hash is retained as the upstream baseline so later updates do not silently replace your edits. The previous review is never reused; a new review uses your configured model provider. A failed validation leaves your edited files in quarantine.

## Skills from a local directory

A skill you added with `skigard add ./my-skill` is an **original**, not a copy of an upstream. The lock records `source = "local"` and no path (the lock is meant to be committed, and a path on your machine means nothing elsewhere), so:

- `skigard update NAME` fetches nothing and says ``local skill, no upstream; change it with `skigard edit NAME` + `skigard adopt NAME`, or `skigard add PATH --force` ``.
- `edit` + `adopt` work as above, but the result is a new version of your own skill, not a fork: no `upstream_hash`, and it is recorded as `mode = "human"` (after `approve`) or `"auto"`. The approval screen calls it `LOCAL EDIT`.
- To take the directory's current content instead, run `skigard add PATH --force`: it is scanned and scored like any `add`, and the entry is re-recorded the same way.

Entries written by older versions record the absolute path as `source` and `location`. They still load and `update` still re-reads that path; they are not migrated. An edit of one is also treated as an edit of an original (no `upstream_hash`), and once it is approved again the entry is written in the new form.
