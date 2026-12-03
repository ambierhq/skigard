# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.8.0] - 2026-12-03

### Added

- **`skigard adopt NAME` can finalize an edited skill before its first approval.** It re-stages and validates the quarantined content, drops the old review, then scans, reviews and scores it under the usual policy. Remote skills retain their source and original upstream hash; no new install is created. If validation fails, the edited copy remains in quarantine.

### Changed

- **Pi reviews and merges can load configured Pi extensions**, including provider extensions. Extensions run code in the reviewer process and can inspect or change prompts and responses and access resources permitted by the sandbox. Use trusted extensions only; the scrubbed environment and sandbox may still prevent a provider from working.
- The bundled skigard skill instructs agents to obtain consent before sending skill contents to a reviewer model provider.

### Fixed

- The npm smoke test cleans up read-only approved skills without failing after a successful test.

## [0.7.0] - 2026-12-01

### Added

- **`settings.max_file_size` makes large vendored files ingest and scan**, so a skill whose bundle exceeds the old per-file caps is no longer rejected or only partly scanned. The default is 16 MiB (16777216 bytes; the old ingest cap was 8 MiB and the scanner stopped reading at 2 MiB), the minimum is 1 MiB and the maximum is 64 MiB. `skigard config set max_file_size 32MB` takes bytes or a size with a unit (`16MB`, `16MiB`, `16384KiB`; every suffix is binary, so `MB` means `MiB`), and `skigard.toml` accepts either form too (it is written back as a byte count). It applies to ingest (`add`, `update`, `adopt`'s baseline rebuild, `edit`/`adopt`, approve, install, marketplace and `migrate`), to the scanner's per-file limit and to its total budget, and it is validated when `skigard.toml` is loaded. The extracted-tree and compressed-archive caps scale with it too: `max(128 MiB, 16 × max_file_size)` and `max(64 MiB, 8 × max_file_size)`, which at the 16 MiB default are 256 MiB and 128 MiB (previously a fixed 128 MiB and 64 MiB); entry, depth and compression-ratio limits are unchanged. Lowering it is allowed anywhere, including in an agent; any raise is refused in a detected agent, and raising it above the 16 MiB default also needs a human terminal, like `mode` and `threshold`.
- **A large text file is now shown to the reviewer, truncated with a marker, instead of being dropped.** The advisory reviewer receives at most 128 KiB of one file with an explicit `skigard: truncated` line, and the file is listed as partly shown, so review coverage stays partial and the reviewer can only raise concern. A file that is not valid UTF-8 is represented by a path-and-size marker line only, and the prompt budget is applied while reading, so memory stays bounded by the 200 KB prompt instead of holding a 128 KiB head per large file.

### Changed

- **The scanner inspects every file up to `max_file_size`.** Its per-file limit is 16 MiB (was 2 MiB) and its whole-skill budget is the same as the ingest extracted-tree cap (`max(128 MiB, 16 × max_file_size)`, 256 MiB at the default), so anything ingest accepts can be inspected completely. `SKG-FS-003` still marks a file above the limit (or a full budget) and makes coverage partial. Long minified lines are handled without skipping them: evidence is capped before secret masking, invisible-character detection avoids a full rune copy, line iteration is lazy and the prefilter no longer allocates a slice per line, so a 10 MB one-line bundle scans in about a second and a newline-dense 16 MiB file allocates about 32 MiB instead of about 1.4 GiB.
- **Ingest defaults.** `safefs.DefaultLimits()` is now `safefs.LimitsFor(16 MiB)`: 16 MiB per file, 256 MiB extracted and 128 MiB compressed, matching the default setting, so call sites and tests without a home behave like a default home. The 10,000-entry, depth and compression-ratio limits are unchanged.

## [0.6.0] - 2026-11-30

### Added

- **`skigard add SOURCE --no-install` approves a skill and installs it nowhere.** The pipeline is the same (fetch to quarantine, scan, review, score, mode and threshold decide) and the decision is recorded in the lock as usual, but nothing is linked into a harness: the output says `approved` and exits 0. The skill waits in `skills/` for `skigard install NAME` or `skigard install NAME --scope project --project DIR`. It cannot be combined with `--to`, `--scope`, `--project`, `--copy`, `--include-unverified` or `--force-install` (a usage error), and it is always allowed inside an agent, which only gets less reach. See `docs/project-installs.md`.
- **`settings.install_on_add`** (default `true`) makes every `add` behave as `--no-install` when set to `false` (`skigard config set install_on_add false`; `config get install_on_add` prints it). Setting it to `false` is allowed anywhere, including in a detected agent; setting it back to `true` needs a human terminal and is refused in an agent, like `mode` and `threshold`, because it widens what a later `add` installs. It is a convenience default, not a security boundary: `skigard install` stays available to agents for approved skills, and there is deliberately no `--install` flag to override it per run.
- **`skigard sync --installed` refreshes only skills that already have an install record** (same path, same mode, same scope): it writes new hash records and updates copy installs, and creates no new installs. It cannot be combined with `--to`, `--scope`, `--project`, `--copy` or `--include-unverified`. After `adopt` or `approve` this is the refresh you want, and it no longer installs a project-only skill globally.

### Changed

- **Upgrade notes.** Plain `skigard sync` is unchanged and still installs every approved skill at user scope into the default harnesses. That is what a new machine needs after cloning the home (the install records in `state/` are git-ignored), and it also installs skills you had kept in one project globally; use `skigard sync --installed` to refresh existing installs only. `adopt`, `verify` and the troubleshooting docs now point at `sync --installed`.
- **`add --json` `decision` values.** `approved` now means "approved into `skills/`, not installed" (`--no-install` or `install_on_add` off). The value that used to mean "approved but the install step failed" is now `install-failed`. Scripts that matched the old `approved` for a failed install should match `install-failed`.

## [0.5.0] - 2026-11-28

### Added

- **`skigard rename OLD NEW`** renames an approved skill in place without re-approval: `skills/`, `reviews/`, the lock entry, installs (symlink and copy), plugin membership and the marketplace move together, trust state and the content hash are unchanged, `SKILL.md` is not rewritten, and it rolls back on error. It needs a human terminal and is refused inside an agent.
- **`skigard init` installs a bundled `skigard` skill on a new home.** The skill (`skills/skigard`, embedded in the binary) teaches agents how to add, create, review, fork, update and troubleshoot skills, and lists the steps that stay human-only. It runs through the normal add pipeline (quarantine, scan, score, then the stored mode and threshold decide; `mode = "auto"` in the lock, or held for `approve` in strict mode), skips the advisory review so `init` sends nothing to a model provider, is never forced, and does nothing when no verified harness is detected or the home already exists. `init --no-skills` skips it. See `docs/bundled-skill.md`.

### Changed

- **A skill added from a local path is an original, not a copy of an upstream.** The lock and the review bundle record `source = "local"` with no machine path. `update` reports `local skill, no upstream` for it, and `edit` + `adopt` of a local original records a normal `human` or `auto` approval with no `upstream_hash`. Remote forks are unchanged. Entries that hold an absolute path still load and update; skm local origins migrate as local.

### Removed

- **skigard is no longer submitted to winget.** The release workflow's `winget` job and the `scripts/winget-*.sh` helpers are gone; nothing was ever published there (the upstream pull requests were closed). The `WINGET_TOKEN` secret is deleted and no workflow uses the `ambierhq/winget-pkgs` fork any more.

## [0.4.0] - 2026-11-27

### Added

- **`skigard adopt NAME` approves automatically like `add` does in auto mode.** It takes `--review`, `--review-harness`, `--mode` and `--threshold` (an agent cannot use a weaker mode or lower threshold than the stored ones), finalizes the edit and then
  reuses the `add` decision: a score at or above the threshold with no hard stop and any required review done is approved as `mode = "auto"` with the fork baseline (`upstream_hash`) kept; strict mode, a lower score, a hard stop, a review that did not run or
  `require_review` leave it in quarantine for a human `approve`, with the reasons. Merge results are never auto-approved. Copy installs of the skill need `skigard sync` afterwards (symlink installs follow `skills/`). `adopt --json` gains `decision`, `mode`, `score`, `reasons`, `scan`, `notes`, `installs_refreshed` and `installs_stale`.
- `scan`, `add`, `update`, `adopt` and `approve` now fold repeated low findings of one rule into a single line with a count, up to three `file:line` locations and one short
  evidence sample; every medium and higher finding is still listed on its own, with evidence cut to one line of the terminal width (by display width, so wide characters never wrap).
  A footer says when the view is a summary. `scan --all` lists every finding; `--json` and SARIF are unchanged.
- **`skigard edit NAME`** copies an approved skill into quarantine as an editable working copy and leaves `skills/`, the lock and the installs untouched, so the approved version
  stays live and pristine until a human approves. `skigard adopt NAME` finalizes the working copy (hash, scan, score; "no changes" leaves it open); `diff` and `approve` compare it
  with the approved version and say so. While a working copy is open, `list`/`status`/`show` call it `editing`, `approve`/`review`/`update` refuse to touch it and `reject` discards it.
  The new `editing` and `in_place` fields in quarantine metadata are additive.
- `adopt` of an edit made in place now rebuilds the comparison baseline: it re-fetches the original upstream at the locked commit (a local source is re-read), keeps it in
  `quarantine/.meta/NAME.base/` only if it hashes to the approved baseline, and `diff`/`approve` compare against it. When it cannot, the approval screen says no comparison is available.
- `settings.marketplace` (`skigard config set marketplace true`, default off) keeps `marketplace/` in sync: it is rebuilt automatically after every approval
  (human, auto, forced, adopt, merge), plugin create/delete/add/remove, `lock upgrade` and `migrate`, and `verify` then requires it (a missing `marketplace/` is an error).
  A failed rebuild is a warning and never undoes the approval; `verify` flags the drift. `config set marketplace true` builds immediately; `false` leaves the directory.

- **`skigard lock protect [NAME...]`** makes approved skills read-only, and `verify` now warns (`skills/NAME is writable`; a failure under `--strict`) about skills approved before read-only existed.
  It removes write bits only, never touches content, hashes, the lock or installs, and is safe in an agent.

- **Local forks.** `skigard adopt NAME` stages your edits of an approved skill into quarantine (it changes nothing else); `skigard approve NAME` then records the
  skill with `mode = "local"` and a new `upstream_hash` in the lock (additive, `omitempty`; the lock `version` stays 1 and old locks load unchanged).
  `verify --require-human` accepts `local` approvals (a human approved them); `status` counts them. `verify` now hints at `adopt` when a skill differs from the lock.
- `update` knows about local edits: it compares upstream with the pinned baseline, reports `up to date (local fork)` and unadopted edits, and when upstream changed
  it puts the new version in quarantine for `skigard diff NAME` (your copy against the new upstream) and never auto-approves it, even in `auto` mode
  (`local_changes` in `--json`). The approval screen warns when approving replaces local edits.
- **`skigard merge NAME [--pick | --with HARNESS] [--note TEXT]`** brings a new upstream version (from `update`) into your locally edited copy. `--pick` is an interactive hunk
  picker on `/dev/tty` (default keep mine; humans only). `--with HARNESS` has a verified reviewer-template harness do the merge with the same confinement as `review`
  (tools and MCP off, empty cwd, scrubbed env, OS sandbox; `--allow-policy-only` as for review) and a strict, hand-parsed output format; invalid output stages nothing. Either way
  only quarantine changes: the result is scanned, scored and approved by a human like anything else (recorded `local`, with `upstream_hash` from the pristine upstream). The quarantine metadata
  records `merge_mode`, `merged_by` and `merge_isolation` (additive), shown on the `approve` screen, in `list` and in `show`. `internal/diff` gained a hunk API.

### Changed

- Approved skills are read-only after approval (dirs `0555`, files `0444`, executable files `0555`; not on Windows) so an in-place edit is a deliberate act. This is a deterrent,
  not a security boundary; the lock hash is. Existing skills become read-only when next approved. `verify` and the marketplace error now point at `adopt` and `edit`. If you delete a home
  by hand, `chmod -R u+w` its `skills/` first.
- `verify` checks the generated marketplace only when `marketplace/` exists (opt-in via `skigard marketplace build`); a home that uses plugins only for
  `install --plugin` no longer fails with "marketplace/ is missing". Once built it is enforced as before, and `marketplace check` still reports a missing directory.

- **Upgrade notes.** A lock that contains `mode = "local"` (written when you approve an edit or a merge) cannot be read by skigard 0.3.0 or older, so upgrade every machine and CI job that shares the home
  before you approve a local fork. Help output (`-h`/`--help`) now goes to stdout, not stderr. `verify --strict` now also fails on the new `skills/NAME is writable` warning; run `skigard lock protect` once.
  The unverified `gemini-cli` reviewer template is gone (reviewers are `claude-code`, `pi` and `omp`; Gemini CLI is still an install target).

### Fixed

- `skigard verify` says "lock, store and installs agree" when no marketplace has been built, and names the marketplace only once `marketplace/` exists.
- Declining the strict-mode prompt in `skigard add` no longer prints the cancellation twice (once in the "waiting for a human" block and again as the final `skigard: cancelled` line); other errors still show in the block.
- The `approve` screen (also shown by a strict-mode `add`) is laid out like `add`: a bold title and an aligned key/value header (`source`, `commit`, `hash`, `replaces`, `merge`), one blank line
  between sections and before the prompt (it used to have none between sections and two after), the scan block indented and printed once (the hash was repeated), the `safety score:` line and
  `-` reasons exactly as `add` prints them (with `mode human` or `local`), and coloured badges (`LOCAL FORK`, `WARNING`, `OVERRIDE`, `NO COMPARISON`, the review verdict) on a terminal. The local-fork
  sentence became a short block with `baseline` and `recorded` rows. `diff` and `approve` now share one "comparing X with Y" phrase (a new skill says every file is shown as added). `adopt` says
  "finalized your edit of" for an `edit` working copy and keeps "staged your local edits of" for an in-place edit. `update` prints the score for a held-back change, and `add` colours its next-step
  hints like every other command. `scripts/pty_view.py` runs any command in a coloured pty for checking output.
- `adopt`, `merge` and `update` now print in the same style as `add`: the scan report is styled on a terminal, a blank line precedes a dim, aligned `next:` block, and `update` shows the
  `safety score:` line in the `add` format. `update` no longer prints an empty `new commit:` for local sources. `merge --with` writes its progress notes to stderr so `--json` stays clean,
  and the approval screen splits the long agent-merge note into two lines.
- `-h` and `--help` now work on every command and subcommand, including groups (`plugin`, `marketplace`, `harness`, `allow`, `lock`, `config`, `review`) and `version`.
  Help goes to stdout with exit 0 (it used to go to stderr for flag-based commands) and never reads, locks or creates the home. A bare group prints a usage error
  (exit 2) that points at `-h`; `skigard help CMD [SUB]` works; group subcommands live in one table that feeds usage, completion and `docs/commands.md`.

## [0.3.0] - 2026-11-27

### Changed

- **BREAKING: `auto_review` is now on by default.** Every `skigard add` and `skigard update` runs the advisory agent review unless you run
  `skigard config set auto_review false` (or use `add --quarantine-only`), which **sends the skill to the model provider of the reviewer harness**.
  The reviewer is the saved `review_harness`, else the first detected, verified reviewer (computed on every run, never written to `skigard.toml`).
  With no verified reviewer installed the review is skipped. Homes that set `auto_review` explicitly keep their choice.
- **BREAKING: a default review that fails to run blocks the automatic install.** `add` leaves the skill in quarantine (exit 1) and `update` keeps the
  changed version in quarantine, with `review did not run: ...` among the reasons. Fix the harness, pick another with `config set review_harness`, or turn reviews off.
- **BREAKING: the risk and score formula changed (`score_version` 2, `ScoreVersion` 2).** The scanner's risk (0 to 100) now counts each rule once, at
  the weight of its worst finding, plus up to three small bumps for repeats, so many identical lines no longer pile up. Safety scores go up for noisy skills, so skills
  that stayed in quarantine before can now clear the threshold and install on their own in `auto` mode. Old locks keep their recorded score and version.
- **BREAKING: scanner rules `2026.4`.** `tool eval "..."` (for example `playwright-cli eval`) is no longer the shell builtin `SKG-EXEC-004`, `npx --no-install`
  is no longer a package install (`SKG-SUPPLY-001`), and `obj.fetch()` is no longer the global `fetch` (`SKG-NET-002`). Skills that were flagged for these now pass them.
- Output labels say which way is better: risk is 0 to 100 and **higher is riskier**; the safety score is 1 to 10 and **higher is safer**.
- On a terminal, output is styled: colour, grouped `scan` findings, Markdown rendering for `show`, styled `review`, `add` outcomes, `diff`, tables for `list` and
  `plugin list`, and `doctor`, `status` and `verify`. Pipes, files, `--json` and `NO_COLOR` stay plain (new package `internal/term`).
- `plugin create|add|remove|delete` print a confirmation line; `plugin list` prints a table.
- claude-code now reviews under the macOS Seatbelt sandbox: its scratch directory is redirected with `CLAUDE_CODE_TMPDIR`, `~/.config/anthropic` is readable and
  `*.lock` entries can be created there. `docs/review.md` lists the per-harness needs.

### Added

- `skigard allow add|list|remove`: a human-only, per-source allow list for `medium` and `low` scanner rules (`[[allow]]` in `skigard.toml`). It never hides `high` or
  `critical` rules, is refused inside an agent, needs `allow` typed at the terminal, and suppressed findings stay counted in the scan output.
- `skigard config get|set review_harness` (`auto` clears the saved choice). `config get auto_review` and `review_harness` show the effective value.
- `show --plain` and `scan --plain` print the raw text with no colours or rendering.
- A spinner with the elapsed time on stderr while a reviewer runs (terminals only, not with `--json`).

### Fixed

- Repeated matches of one rule no longer inflate the risk number, so large, repetitive skills are no longer scored down for the same habit many times.

### Security

- `allow` is a human step with the same agent refusal as `approve`; an agent cannot widen what the scanner reports. `approve`, `--force-install` and `config set mode|threshold` are unchanged.
- Styled output only touches text that has already been escaped with `util.Clean`, so untrusted skill text cannot inject terminal escape sequences.
- The default review sends the skill to a model provider; see the BREAKING note above and the [threat model](docs/threat-model.md#reviewing-agents-what-leaves-your-machine).

## [0.2.0] - 2026-11-20

### Changed

- **BREAKING: `skigard add` now installs by default in `auto` mode.** Scripts and agents that relied on `add` only fetching and scanning will now
  get a skill installed if it clears the threshold. Use `add --quarantine-only` for the old behaviour, or `skigard config set mode strict` to
  require a human first. It fetches to quarantine, scans, scores the skill from 1 to 10 (10 = no concern) with reasons, and in the
  default `auto` mode approves and installs it if the score is at or above the threshold (default 7) and there is no hard stop. Otherwise it stays in
  quarantine with a warning and the commands to continue. The old behaviour (fetch and scan only) is `add --quarantine-only`. `review`, `approve`,
  `reject` and `install` work unchanged.
- skigard is now described as "A safer way to manage agent skills": it scans and scores each skill from 1 to 10, pins the exact bytes in a
  lockfile and installs in one command. It no longer claims that "nothing reaches your agents until a human approves"; a human still approves in
  `strict` mode and for any skill below the threshold. It never claims to prove a skill safe.
- Automatic approvals record `by = "skigard (auto)"` instead of the OS user; `mode = "auto"` is unchanged. That value is reserved and a lock that uses it with another mode fails to load.
- `update` in `auto` mode installs a changed skill only if it scores at or above the threshold, has no hard stop and does not score lower than the
  approved version; otherwise it goes back to quarantine with the diff. `strict` mode is unchanged.
- Docs and site: install status, pinned versions (`v0.1.2`), provenance wording and test coverage statements brought in line with what is verified (winget #484914 and nixpkgs #590787 are in review; Windows is CI-tested only; the Linux sandboxed review was not run by hand). No code change.
- Release workflow: the winget job updates our open PR while the package is not in microsoft/winget-pkgs yet, instead of opening a second one.

### Fixed

- `skigard add SRC --name X` with a name that does not match the skill no longer prints `"X" was approved but installing failed: <nil>` before the real error.

### Added

- `add` flags `--mode strict|auto`, `--threshold N`, `--review`, `--force-install` and `--quarantine-only`.
- `skigard config get|set mode|threshold|auto_review` (`skigard.toml` `[settings]`). `set` of `mode` and `threshold` needs a human terminal.
- Safety score with tiers `ok`, `caution` and `blocked`, and hard stops (scanner `block`, reviewer `fail`) that are never auto-installed. `ScoreVersion` is recorded in the lock.
- Lock approvals record `mode` (`human`, `auto`, `forced`), `score`, `threshold` and `score_version`. Older locks read as `human`; the lock `version` stays 1.
- `skigard verify --require-human` fails if any approval is `auto` or `forced`. `list`, `show` and `status` show mode and score.

### Security

- Inside a detected agent, `--force-install` and `config set mode|threshold` are refused, and `--mode`/`--threshold` can only be stricter than the stored setting.
  `approve` is unchanged (terminal only, no bypass). Detection is best effort (environment and ancestor processes). In `auto` mode an agent that runs `add` can install skills that clear your threshold; this is recorded as `mode = "auto"`. Set `mode` to `strict` to prevent it. See the [threat model](docs/threat-model.md).

## [0.1.2] - 2026-11-20

### Added

- Best-effort agent detection: `approve` also refuses when an ancestor process is a known agent harness (by binary name or environment marker), which catches the `script`/pty one-liner even when the agent variable was stripped. The refusal no longer names the variable. It is evadable by re-parenting (documented in the threat model).
- npm packages published: `skigard` and the six `@ambierhq/skigard-<os>-<cpu>` packages (`npx skigard`, `npm i -g skigard`).

### Changed

- Wording: approval is described as needing a human at a terminal, with the pseudo-terminal limitation documented (threat model, README, FAQ, SECURITY.md). The one-line pitch no longer claims that nothing can reach an agent without approval. Quick start uses a small passing sample (`examples/hello-skill`).
- Scanner rules `2026.3` (37 rules). New: `SKG-OBF-006` encoded PowerShell command, `SKG-SUPPLY-003` indirect "fetch the real
  instructions" without a URL, `SKG-SUPPLY-004` package install hooks. Extended: `SKG-EXEC-002` (python `pty.spawn` shell,
  socket `dup2`), `SKG-EXEC-003` (`rm -rf --no-preserve-root /`), `SKG-PROMPT-001/002/003` (disregard/forget synonyms, "the
  person you work for", auto-approve). `SKG-OBF-003` no longer fires on `data:font/` and `data:image/` URIs.

### Fixed

- `skigard version` now reports the module version for `go install ...@vX.Y.Z` builds (previously `dev`), and `dev+<commit>` (`-dirty` if modified) for local VCS builds. GoReleaser ldflags still win.

## [0.1.1] - 2026-11-19

Use this release. `v0.1.0` was tagged a few minutes earlier; its release assets were published, but the release workflow failed in the
publisher step (a templating error in the token settings, fixed in #26), so the Scoop bucket and the Homebrew tap were not updated.

### Added

- Quarantine-first fetching from GitHub (as archives, never `git`) and local paths, with hostile-archive handling.
- Deterministic scanner with 34 rules and capability chains; text, JSON and SARIF output.
- Advisory agent review through installed harnesses, tools off, inside an OS sandbox on macOS and Linux.
- Human-only `approve` (terminal device, no bypass), hash-pinned `skigard.lock`, `install`, `sync`, `update`, `verify`.
- Content hash v2: identical on every OS, with a separate exec set, and `skigard lock upgrade` for older locks.
- Registry of 78 agent harnesses with detection and installs, plugins and a generated Claude Code / OMP marketplace.
- Windows support (amd64, arm64), including `approve` through the console.
- Release pipeline: signed, SBOM-ed archives and Linux packages, shell and PowerShell installers.
- Documentation, brand assets and a generated command reference.

### Known issues

- The winget manifest was submitted by hand ([winget-pkgs#484409](https://github.com/microsoft/winget-pkgs/pull/484409)) after the workflow's
  winget step timed out; the Homebrew formula was pushed by hand too. The workflow now does both in separate jobs.
- The `v0.1.1` build provenance attestations were added after the release (`gh attestation verify ... --repo ambierhq/skigard` works). Checksums are signed with cosign.

[Unreleased]: https://github.com/ambierhq/skigard/compare/v0.7.0...HEAD
[0.7.0]: https://github.com/ambierhq/skigard/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/ambierhq/skigard/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/ambierhq/skigard/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/ambierhq/skigard/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/ambierhq/skigard/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/ambierhq/skigard/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/ambierhq/skigard/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/ambierhq/skigard/releases/tag/v0.1.1
