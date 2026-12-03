# shifu

A senior engineer with a thousand years of experience, pairing with you in
[Claude Code](https://docs.claude.com/en/docs/claude-code).

You give it a task. It builds the task first in an isolated copy of your repo and proves it works:
the build, the tests, the app on a device. Then it hands the work over as a step-by-step course
on a local website. Every step has the code and the reason behind it, plus when to commit, the
commit message, and when to push. You build it yourself, and when a reviewer asks "why did you do
it this way?", you know.

![A shifu course: the step rail with finished steps sealed, a diff to apply, and the reason for it](docs/step.png)

## Why

Vibe coding ships code you cannot explain, and code review finds out. A plan written before the
work misses things. shifu writes the course from a finished, verified implementation, so the code
you copy is code that already ran, and the effort goes into the part you cannot copy: why.

Copying is fine. Understanding is the point, and over time you need shifu less.

## How it works

```
get-shifu.sh            install the base skill (once)
/shifu-setup            birth (once): detects your machine and repos, interviews you,
                        imports your old notes, and generates your personal /shifu
/shifu <task>           every task:
                          1. understand the task and how your repo does this kind of change
                          2. build it in an isolated clone, commit by commit, tests green
                          3. verify: tests, lint, the app on a device, before/after screenshots
                          4. show you the result; change it until you accept it
                          5. publish the course on http://127.0.0.1:4747
                          6. you build it yourself, ticking steps as you go
/shifu done             what you learned becomes lessons; the clone is removed
```

**The base is the same for everyone; your shifu is not.** Birth turns the public base into a
personal skill in `~/.claude/skills/shifu`, fitted to your machine, your repos (Kotlin
Multiplatform or Java legacy, Compose or Views), your team's commit convention, your push habit,
your company's rules, and the language and depth you want explanations in. It keeps learning:
every finished project can add lessons, and new repos are learned the first time you use them.

## Install

One command, no git clone, no GitHub login:

```bash
curl -fLO https://raw.githubusercontent.com/deffaalaika/shifu/main/get-shifu.sh
bash get-shifu.sh
```

The script downloads the package for your platform from the
[latest release](../../releases/latest), verifies its SHA-256 checksum and installs the base
skill into `~/.claude/skills/shifu-setup`. Then open Claude Code and type:

```
/shifu-setup
```

Birth takes about ten minutes and can be stopped and resumed. If `/shifu-setup` does not appear,
start a new Claude Code session.

<details>
<summary>Install manually, or build from source</summary>

From the [latest release](../../releases/latest), download `SHA256SUMS` and the zip for your
platform (`shifu-darwin-arm64.zip`, `shifu-darwin-amd64.zip`, `shifu-linux-amd64.zip`,
`shifu-linux-arm64.zip`) into one folder, put `get-shifu.sh` next to them, and run:

```bash
bash get-shifu.sh .
```

Nothing in that folder is changed or deleted. If your machine does not allow downloaded binaries,
build it with Go 1.26 or newer instead:

```bash
bash get-shifu.sh --from-source
```

</details>

## Daily use

Open Claude Code in the repo you are working in.

| Command | What it does |
|---|---|
| `/shifu <task or user story>` | Builds and verifies the task, shows you the result, then publishes the course. |
| `/shifu ask <project> <step> <question>` | Asks about one step. The "Ask senior" button on each step copies this for you. The answer is saved under the step. |
| `/shifu verify [project]` | Checks your commits against the course: build, tests, the app, and how your code differs from the reference. |
| `/shifu done [project]` | A short retro; what you learned becomes lessons for future courses. |
| `/shifu resume [project]` | Continues a project that was interrupted. |
| `/shifu open` | Opens the website. |

### Build mode and plan mode

Some companies do not allow AI to write code. Birth asks, per repo:

- **Build mode**: shifu writes and runs the code in a separate clone under `~/.shifu/work`,
  verifies it, and the course shows exactly that code.
- **Plan mode**: shifu only reads your repo, plans the change and writes the course without
  running it first. After you commit, `/shifu verify` checks your work.

In both modes your own repo is never changed by shifu. A guard hook enforces this, and plan
mode too: for a plan-mode repo Claude cannot make a clone or write code, even by mistake.

## The website

Every project gets a page, and the history of all of them stays: projects in progress first, then
finished ones.

The website runs only while you use it. Claude starts it when a course is published, and
`/shifu open` starts it any time, and so does `shifu-open` in any terminal, without Claude Code
(setup offers this command). An open page keeps it running, and it stops on its own 30
minutes after the last page closes. Nothing starts at login or keeps running in the background.

- Tick steps as you finish them; finished steps get the master's seal, and the page remembers
  where you stopped.
- Diffs with line numbers, "Copy new code" and "Copy old code", and the whole file when you need
  context.
- A commit card at the end of every module: what to stage, the message, whether to push now and
  why.
- "If a reviewer asks" questions with answers, and an optional code-review practice (quiz and
  essay) that you check yourself, with no AI involved.
- Notes per step, search across every project, and a page per concept showing every place you
  used it.
- Keyboard: `j`/`k` next and previous step, `x` tick, `/` search, `?` help.
- Labels follow the language in your profile (English and Indonesian so far); courses are
  written in that language too.

It is a single small Go binary serving plain HTML, CSS and JavaScript on `127.0.0.1` only, with no
external requests. Data lives in `~/.shifu`.

![The top of a course: progress, before and after screenshots](docs/course.png)

## Safety and privacy

- **Your repo is never touched.** While `/shifu` runs, a hook blocks Claude from editing files,
  running state-changing git commands, or running source-rewriting Gradle tasks in your repos.
  Work happens only in clones under `~/.shifu/work`.
- **Nothing is ever pushed** by shifu, anywhere.
- **The website only listens on 127.0.0.1** and rejects requests from other sites.
- During `/shifu`, Claude reads your code, test output and, if you allowed it at birth,
  screenshots and logs, as with any Claude Code session. Use debug builds and test accounts.
- Courses can contain your company's code. They stay in `~/.shifu` on your machine; nothing
  generated is ever sent to GitHub.

## Update

```bash
bash get-shifu.sh --force
```

then in Claude Code:

```
/shifu-setup update
```

Your answers, lessons, repo notes and `~/.claude/skills/shifu/custom.md` are kept. Updating also
removes the login item that older versions could add, since the website now runs only while you
use it.

## Uninstall

```bash
~/.claude/skills/shifu-setup/bin/shifu down
rm -rf ~/.claude/skills/shifu-setup ~/.claude/skills/shifu ~/.shifu
```

and remove the `alias shifu-open=` line from `~/.zshrc` (or `~/.bashrc`) if setup added it.

## Requirements

- macOS or Linux, with `curl`, `unzip` and `shasum` (or `sha256sum`)
- [Claude Code](https://docs.claude.com/en/docs/claude-code) and `git`
- For Android device checks: the Android SDK with `adb` and an emulator or a device

## What is in this repo

| Path | Content |
|---|---|
| `skill/` | The base skill: `SKILL.md`, birth and interview guides, the course format, playbooks (Android, backend, web, iOS, generic) and the templates of the personal skill |
| `cmd/shifu`, `internal/` | The `shifu` binary: course compiler, reference extraction, website, guard hook, detection, rendering |
| `web/` | The website (no framework, no build step) |
| `get-shifu.sh`, `install.sh` | Installers |
| `build-release.sh` | Builds the release zips, the source archive and `SHA256SUMS` |
| `tests/install_test.sh` | End-to-end test of the release and the installers |
| `docs/` | Design and implementation plan |

## Development

```bash
go test ./...
bash tests/install_test.sh
bash build-release.sh v0.1.0
```

## License

[MIT](LICENSE)
