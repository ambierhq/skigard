# Create a local skill

A local skill is an original with no upstream. It goes through the same scan, score and approval as any other.

## 1. Write it outside skigard's home

```
my-skill/
  SKILL.md
  references/   optional
  scripts/      optional, keep few and short
```

```markdown
---
name: my-skill
description: What it does, and when to use it (one or two sentences).
---

# my-skill

Instructions for the agent.
```

- `name`: lowercase letters, digits, single hyphens, max 64. It must match the directory name.
- Put the trigger in `description`: agents choose skills by it.
- The scanner matches text, not intent. Do not quote credential paths, pipe-to-shell commands or prompt-override phrases, even as warnings. Describe them in other words. See `docs/writing-safe-skills.md`.

## 2. Add it

Check `skigard config get` first. If `auto_review` is on or `--review` is requested, explain that the local skill contents may be sent to a reviewer model provider and obtain the user's consent before adding. Without consent, `--quarantine-only` fetches and scans without review. Do not change review settings without asking.

```sh
skigard add ./my-skill
```

Auto mode and a good score: installed. Otherwise it waits in quarantine for `skigard approve my-skill` (human).

## 3. Change it later

Before `adopt` or re-adding, check `auto_review` and obtain consent if a review would send the skill to a model provider, as above.

```sh
skigard edit my-skill      # working copy in quarantine
# change files in ~/.config/skigard/quarantine/my-skill
skigard diff my-skill
skigard adopt my-skill     # scan, score, approve per mode
```

Or take the directory as it is now: `skigard add ./my-skill --force`.

`skigard update my-skill` does nothing for a local skill: there is no upstream.

## Share it

Push the directory to GitHub. Others run `skigard add github:you/repo/my-skill`.
