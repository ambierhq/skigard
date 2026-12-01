# Approve and review

## When a skill needs approval

`add`, `update` and `adopt` leave a skill in quarantine when: `strict` mode, score below the threshold, scanner `block`, reviewer `fail`, or a review that did not run.

## What you (the agent) can do

```sh
skigard list                     # what is waiting
skigard scan NAME --all          # every finding with file and line
skigard show NAME                # SKILL.md and file list
skigard diff NAME                # change against the approved version
skigard review NAME              # advisory review by another harness (sends the skill to a model provider: ask first)
skigard review NAME --manual     # print the prompt and files, read them yourself
skigard review record NAME --verdict pass|concerns|fail --summary "..." --by "agent name"
skigard reject NAME              # delete from quarantine
```

To review a skill yourself, use the `review-skill` skill if it is installed. A review is advisory: it can only add doubt, never lower a finding or approve.

If an unapproved quarantined skill was edited, run `skigard adopt NAME` to re-stage and rescan the current bytes before approval; this clears the old review and can auto-approve according to the configured policy. `auto_review` or `--review` sends the skill to a model provider, so ask the user before invoking adopt if either will request a review. See [edit-and-fork.md](edit-and-fork.md).

## What the user does

In their own terminal:

```sh
skigard approve NAME
```

They see the scan, the review and the diff, then type the name. There is no `--yes`.

| Situation | User runs |
|---|---|
| Scanner block or failing review, user has read it and accepts | `skigard approve NAME --override --reason "why"` |
| Noisy medium/low rule from a trusted source | `skigard allow add SOURCE RULE --reason "why"` |
| Accept current low/medium findings | `skigard approve NAME --accept "reason"` |
| Skills should auto-install from now on | `skigard config set mode auto`, `config set threshold 7` |

After approval, install with `skigard install NAME` (or into one project: `--scope project --project DIR`). `approve` never installs, and neither does plain `sync` unless the user wants every approved skill global; `skigard sync --installed` refreshes existing installs only.

## Report to the user

Say: the score and its reasons, what blocked it, whether a review ran, and the exact command for them. Do not say a skill is safe. A pass means the rules found nothing.
