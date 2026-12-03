# Interview

One message per section. Every question carries your proposed answer, taken from detection or
from what the developer already wrote, so they can reply "ok". Ask in their language. Explain a
question in one short clause only when its effect is not obvious.

## You

| Question | Default from | answers.json |
|---|---|---|
| What should I call you? | `git config user.name` (first name) | `you.name` |
| Which roles describe your work (android, ios, web, backend, data, other)? | detected repos and toolchains | `you.roles` |
| Your level: junior, mid, senior or lead? | ask; no default | `you.level` |
| Main languages and frameworks? | repo detection (kotlin, compose, java, kmp, ...) | `you.stack` |
| Course language? | the language they write to you in | `you.language` |
| Tone: casual, neutral or formal? | how they write to you | `you.tone` |
| How deep should explanations go: from-zero (every concept explained), adaptive (new concepts in full, known ones as a short reminder) or concise (only what is specific to the task)? | adaptive | `you.depth` |
| What do you want to get better at? | free text | `you.growth` |

## Rules

| Question | Default | answers.json |
|---|---|---|
| May Claude write and run code in a separate clone of your repos? Some companies forbid AI writing code. Yes means **build mode** (Claude builds and verifies first, then writes the course). No means **plan mode** (Claude only reads, plans and writes the course; it checks your commits afterwards). | yes, unless their CLAUDE.md or notes say otherwise | `rules.aiWritesCode` |
| May screenshots, logs and screen content be sent to Claude? | yes, with test accounts and debug builds | `rules.shareScreens` |
| Devices: physical device first, emulator, or none? Which emulator, and with a window or headless? | detected AVDs and devices; headless | `rules.device` |
| Anything Claude must never do in your work? | from their CLAUDE.md | `rules.never` |

## Repos

Per repo, after showing the detection summary:

| Question | Default | answers.json |
|---|---|---|
| Name to use for it | folder name | `repos[].name` |
| Branch work starts from | detected default branch | `repos[].base` |
| Mode for this repo | from `rules.aiWritesCode` | `repos[].mode` |
| Files the build needs that git does not track (copied into the reference clone) | detected build files | `repos[].copy` |
| Build, test, lint and run commands | from the playbook and scripts | `repos[].commands` |
| Does it depend on another of your repos (for example a library published as an artifact)? | none | `repos[].dependsOn` |
| Playbook | detected (`android`, `ios`, `web`, `backend`, `generic`) | `repos[].playbook` |

### Repo notes template

Write `~/.shifu/profile/repos/<name>.md`:

```markdown
# <name>

Path `<path>` · base `<branch>` · mode `<build|plan>` · playbook `<playbook>`

## Stack and structure
Modules, layers, DI, UI toolkit, how a feature is laid out. Name one existing feature as the
model to follow, with its files.

## Conventions in the code
Naming, packages, state handling, error handling, test style. Each with one real file as example.

## Build, test, lint, run
Exact commands, how long they take, what passing looks like.

## Verification
How to see a change working: device or emulator steps, the app id and launch activity, test
accounts, screenshot tests only if the repo already has them.

## Files the build needs that git does not track
The copy list, and what each file is for.

## Pitfalls
What breaks here: slow tasks, flaky tests, generated code, artifacts consumed from other repos.

## Team rules
From CLAUDE.md, CONTRIBUTING, the PR template, and what the developer told you.
```

## Git and team

| Question | Default from | answers.json |
|---|---|---|
| Branch naming pattern (`{slug}`, `{ticket}`) | most used branch prefix, else `feat/{slug}` | `git.branch` |
| Commit messages: follow each repo's own style, conventional commits, ticket-prefixed, or your template? | `repo` when the repos show a clear style | `git.convention`, `git.template`, `git.ticket` |
| When do you push: after every commit, first and last commit, or only at the end? | each-commit | `git.push` |
| Pull requests: draft early? template? | from the PR template | `git.pr` |
| Merge strategy: squash, merge, rebase? | unknown | `git.merge` |
| What do reviewers on your team usually ask about? | ask; examples: naming, tests, error handling, performance | `git.reviewers` |

## Lessons

Ask whether they have old prompts, tutorials or notes worth keeping, for example a prompt that
produced a step-by-step tutorial before, or notes from earlier projects. Accept pasted text or
paths. Distill only durable, reusable lessons, one line each:

```markdown
# Lessons

- <rule in one line>. Why: <one line>. (source: <where it came from>, <YYYY-MM-DD>)
```

Leave out anything specific to one past task, and anything that conflicts with the current
repos (note the conflict instead).

## Website

| Question | Default | answers.json |
|---|---|---|
| Port | 4747, or the next free one | `website.port` |
| Open the browser when a course is published? | yes | `website.openBrowser` |
| Add a terminal command that opens the website without Claude Code? | yes, named `shifu-open` | not saved: written to the shell's startup file (birth step 7) |
