# shifu — design

Status: draft for approval · 2026-12-02

## 1. Summary

`shifu` is a Claude Code skill that turns Claude into a senior engineer
with a thousand years of experience, pairing with a fresh-graduate junior.

For each task, Claude first does the whole job itself in an isolated copy
of the repo (code, build, tests, running the app) until the developer
accepts the result. The developer's own folder and branches are never
touched. Then Claude publishes a step-by-step course to a local website.
Every step has the code (copy-paste is fine) **and the reason behind it**,
plus when to commit, the suggested commit message, and when to push. The
developer builds the same thing themselves and can defend every line in
code review.

The public base is identical for everyone. Right after install, the base
runs a one-time **birth**: it inspects the machine and the developer's
repos, interviews the developer, imports their old notes, and generates a
**personal skill**. From then on, every task uses the personal skill.

## 2. Why

- Vibe coding ships code the developer can't explain; code review exposes it.
- Plans written before the work is done miss things. A course derived from
  a finished, verified implementation doesn't.
- Every developer, app and company differs: Android KMP vs. Java legacy,
  backend with no emulator, commit templates, company rules about whether
  AI may write code. One public skill can't encode that; a generated
  personal skill can.
- Long-term goal: need this skill less over time. While it's in use, the
  courses stay complete (full code); the reasoning is what builds
  independence.

## 3. Goals, non-goals, anti-goals

**Goals**
- G1 One-command install, no git clone, no GitHub login (works on machines
  that can open GitHub but can't sign in). macOS and Linux.
- G2 One-time birth produces the personal skill; later base updates
  regenerate it without re-asking anything.
- G3 `/shifu <task>` delivers a verified implementation (kept as an answer
  key), developer acceptance, then a course on the local website.
- G4 Website: dark, calm, fast; no framework, no CDN; progress tracker,
  history of every project, search, concept pages, personal notes,
  "ask senior" buttons.
- G5 Optional code-review practice per project (Claude asks each time):
  quiz + essay on the website, self-checked, zero AI tokens at practice
  time.
- G6 The personal skill grows: lessons after each project (with approval),
  new repos learned on first use.

**Non-goals (v1):** Windows; hiding or fading code; AI grading of practice
answers; asking Claude from inside the website; syncing data between
machines; team-shared courses.

**Anti-goals (failure even if it "works")**
- A step with code but no reason.
- Course code that doesn't compile when followed in order.
- Generic AI-looking UI: gradients, glassmorphism, emoji icons, card soup,
  gray-on-gray low contrast.
- Touching the developer's working tree or branches, or pushing anything,
  unless told to.
- Company code leaving the machine (localhost-only website, data in the
  home folder, nothing generated ever goes to GitHub).
- Personal or company specifics inside the public base.
- A birth interview so long or repetitive that nobody finishes it.

## 4. The flow

```
get-shifu.sh            install base -> ~/.claude/skills/shifu-setup
/shifu-setup            birth (once): detect, interview, import notes,
                        generate -> ~/.claude/skills/shifu (private)
/shifu <task>           every project:
   1 understand  2 analyze  3 build + verify (isolated)
   4 demo -> developer accepts  5 practice? (ask)
   6 course -> website  7 developer follows, asks questions
/shifu done             retro -> lessons; remove the answer key
/shifu-setup update     after a base update: regenerate, no interview
```

## 5. Components

- **Base skill `shifu-setup`** — birth/update instructions, templates,
  playbooks. `~/.claude/skills/shifu-setup/`, replaced on update.
- **Personal skill `shifu`** — generated workflow + profile + repo notes +
  lessons. `~/.claude/skills/shifu/`, never touched by the installer.
- **`shifu` binary (Go)** — CLI for Claude (extract, compile, validate,
  publish, progress, render skill) and the web server. Ships inside the
  base skill (`bin/shifu`).
- **Data** — profile answers, projects, progress, screenshots, worktrees.
  `~/.shifu/`.
- **Website** — static single-page app served by the binary at
  `http://127.0.0.1:<port>`.

## 6. Birth: `/shifu-setup`

Detection first, questions second: never ask what can be detected; show
what was found and ask only to confirm or fill gaps. Every section has
defaults the developer can accept in one reply.

1. **Detect:** OS/arch, shell, git config, toolchains (JDK, Android SDK,
   emulator, AVDs, adb devices, Xcode/simctl, Node, Go, Python, Docker,
   Flutter), existing Claude Code instructions (`~/.claude/CLAUDE.md`) and
   skills (e.g. an Android field-notes skill), and whether the binary runs
   (`shifu doctor`).
2. **Interview**, in resumable sections (saved after each one to
   `~/.shifu/profile/answers.json`):
   - *You:* what to call you, role(s), experience level, stack, course
     language, tone, explanation depth, what you want to get better at.
   - *Rules:* may Claude write and run code in your repos (build mode vs.
     plan mode, overridable per repo); may screenshots/logs be sent to
     Claude; device preferences (visible/headless, physical first); things
     Claude must never do.
   - *Git and team:* branch naming, commit convention/template, ticket IDs,
     push habit, PR habit (draft early? template?), merge strategy, what
     reviewers usually ask about.
   - *Repos:* which folders you work in. Per repo: stack (Gradle modules,
     KMP, Java/Kotlin, Compose/XML, DI, architecture, test and lint tools,
     CI), base branch, commit style from `git log`, ignored files needed to
     build (`local.properties`, `google-services.json`, `.env`, …), and
     links between repos (artifacts published by one, consumed by
     another). Summary shown; developer confirms.
   - *Lessons:* paste or point to old prompts, tutorials, notes. Claude
     distills durable rules and pitfalls; developer confirms.
   - *Website:* port, start at login (launchd/systemd), open browser
     automatically.
3. **Generate:** the binary renders the personal skill from templates +
   answers (`shifu skill render`, deterministic, no tokens). Claude-written
   parts (repo notes, lessons, adapted playbook notes) are data files
   included as-is. `custom.md` is never overwritten — the place for hand
   edits.
4. **Self-test:** start the website, publish a built-in "Welcome / how to
   use" page (template, no tokens), optionally run each repo's baseline
   build/test once to confirm commands. If `/shifu` isn't listed yet, tell
   the developer to start a new Claude Code session.

Also: `/shifu-setup update` (re-render from stored answers with new
templates), `/shifu-setup edit` (redo one section),
`/shifu-setup add-repo <path>`.

## 7. The personal skill: `/shifu`

Runs only when invoked (`disable-model-invocation: true`). Commands:
`<task>`, `resume`, `ask <project> <step> <question>`, `verify`, `done`,
`open`.

### Build mode (default where allowed)

1. **Understand** — restate task and acceptance criteria; ask only what
   blocks.
2. **Analyze** — find relevant code and the repo's own patterns; pick an
   approach; record the alternatives and why not (feeds the "why").
3. **Build in isolation** — a local clone (`git clone --local`, objects
   hard-linked, fast) under `~/.shifu/work/`, from the base branch. Not a
   worktree: the developer's repo, even its branch list, stays untouched.
   Never pushed. Copy the ignored build files listed in the repo profile.
   Implement as exactly
   the commits the developer will make: each atomic, includes its tests,
   builds and passes tests on its own (checked commit by commit). Messages
   follow the repo's convention and become the suggested messages, so they
   carry **no AI attribution lines**.
4. **Verify** — per playbook: unit tests, lint, build, install and run on
   device/emulator, before/after screenshots (the "before" build comes from
   the base commit); screenshot tests only if the repo already uses them.
   Anything added only to verify never enters the reference commits.
5. **Demo → acceptance** — what changed, test output, screenshots. Iterate
   until the developer says it's right.
6. **Practice?** — ask whether this project gets a code-review practice
   section.
7. **Course** — `shifu project extract` snapshots the reference commits;
   Claude writes `course.md`; `shifu project compile` resolves code
   references and validates; `shifu project publish`. Give the URL.
8. **While the developer follows** — answer questions; the website's
   "ask senior" button copies `/shifu ask <project> <step>` so Claude loads
   exactly that step. Answers can be saved to the step on the website.
9. **`/shifu done`** — retro (what was confusing, what to change) →
   proposed lesson edits, applied on approval; remove the reference clone
   after asking.

Reference clones can use GBs (Gradle caches per folder); they're removed
on `done`.

**Guard.** Like mandor, the skill installs a `PreToolUse` hook
(`shifu guard`) while it runs: it blocks edits and state-changing git in
the developer's repos and allows them only under `~/.shifu/`. In plan mode
it blocks code writes everywhere except the course files. Birth offers to
add `~/.shifu` to Claude Code's allowed directories so writing course files
doesn't prompt every time.

### Plan mode (where the developer's rules forbid Claude writing code)

No code written anywhere, not even in a clone. Claude analyzes and may run
existing builds/tests read-only, writes the course with inline code, and
the website marks it "not pre-verified". `/shifu verify` checks the
developer's commits (build, tests, device) against the course and reports
on the project page.

### Size

More than ~8 commits → split into parts on the same project page.

## 8. The course

What the developer sees for one step:

```
Step 2.3  Expose login state as StateFlow        [ ] done
What    Add uiState: StateFlow<LoginUiState>
        to LoginViewModel.
Why     Survives rotation; one source of truth.
        LiveData would work, but this repo
        standardizes on Flow (FeedViewModel.kt),
        so a reviewer expects Flow.
Code    …/LoginViewModel.kt  modify: find → replace
                                           [copy]
Verify  ./gradlew :app:testDebugUnitTest
        --tests "*LoginViewModelTest*" → 3 passed
Watch   Collect with repeatOnLifecycle, or the
        flow keeps running in background.
Concepts  StateFlow (new) · repeatOnLifecycle (2×)
                          [ask senior]  [notes]
```

End of each module:

```
Commit 2 of 4
  feat(login): expose login state via StateFlow
Why here  ViewModel + its test stand alone and
          pass; the UI comes next.
  git add …/LoginViewModel.kt …/LoginViewModelTest.kt
  git commit -m "feat(login): expose login state …"
Push now  git push -u origin feat/login-state
          backs up work, CI runs the tests.
If a reviewer asks  "Why not LiveData?" → …
```

**Project page:** overview (task, acceptance criteria, approach and
rejected alternatives, files touched, before/after screenshots) → setup
(branch) → modules → pull request (title, body) → practice (optional) →
concepts introduced.

**Source format.** Claude writes Markdown with a few directives and never
retypes code:
- `@code c1 path/File.kt` (all hunks of that file in commit 1) or
  `@code c1 path/File.kt#2` (hunk 2 only)
- `@commit c1`, `@push now|later`, `@concepts a, b`
- `@generated path` — binary/generated files come from a command step,
  never pasted
- Plan mode allows inline fenced code instead of `@code`.

**Validation** (compile fails otherwise): every hunk of every reference
commit is shown exactly once; modules map 1:1 to commits, in order; every
step has What and Why; every commit has a reason and a message; binary
files are covered by `@generated`; referenced concepts exist.

**Code display:** new files in full; modified files as find → replace with
enough context, plus a "show whole file" toggle.

## 9. The website

- **Pages:** Home (in progress first with "continue at step X", history,
  search), Project, Concepts (index + one page per concept, gathering
  explanations across projects and where each was used), Search.
- **Interactions:** tick steps, notes per step (autosave), copy buttons,
  keyboard (j/k step, x done, / search), "ask senior" copy.
- **Practice:** multiple choice with explanations; essays with "reveal model
  answer + key points" and a self-rating. Stored in progress; no AI.
- **Look:** dark and calm for long sessions. Near-black (not pure black)
  background, one accent, semantic colors only for status, system fonts (no
  web fonts), monospace for code and numbers, prose ~72ch, hierarchy from
  type and spacing rather than boxes. Same family as speedtest-monitoring.
  Respects reduced motion; AA contrast; works on narrow screens.
- **Light:** no framework, no CDN, no build step; JS+CSS well under
  100 KB; project data loaded on demand; images lazy and downscaled; syntax
  highlighting done at compile time (no highlighter in the browser).
- **Safety:** binds 127.0.0.1 only; rejects foreign Host headers (DNS
  rebinding) and writes without a custom header; data folder mode 700; no
  outbound network calls.

## 10. Data layout

```
~/.shifu/
  profile/answers.json  profile/detected.json
  projects/<id>/course.md  reference.json  project.json
                progress.json  assets/
  work/<id>/<repo>/      (reference clones)
  server.json            (port, pid)
```

Project id: `YYYY-MM-DD-<slug>`.

## 11. Distribution and updates

- Repo `github.com/deffaalaika/shifu`, MIT, English.
- Release assets per platform: `shifu-darwin-arm64.zip`, `-darwin-amd64`,
  `-linux-amd64`, `-linux-arm64`, plus `SHA256SUMS`.
- `get-shifu.sh` (curl-able): detect platform, download, verify checksum,
  unzip, run `install.sh` → `~/.claude/skills/shifu-setup` (no overwrite
  without `--force`; backup on force), clear the macOS quarantine flag, run
  `shifu doctor`.
- If the prebuilt binary can't run and Go is installed, setup builds it from
  the bundled source; otherwise it says why and how to fix
  (e.g. `brew install go`).
- Updates: rerun `get-shifu.sh --force`; the personal skill notices the new
  version and suggests `/shifu-setup update`.

## 12. Testing the base

- Go unit tests: diff extraction (renames, deletes, binary files), course
  parsing and validation, skill rendering, server (progress writes, Host
  check, write header), search index.
- Installer tests: fresh install, no overwrite, `--force` with backup,
  checksum mismatch.
- End-to-end before release: full build-mode flow on a clone of
  MusicPlayerApp (Kotlin/Android: Gradle, emulator, screenshots) and a
  generic flow on nodejs-basic; website checked through screenshots; birth
  run against a throwaway profile.

## 13. Approaches considered

**Shape of the personal skill**
- A. Thin profile that the base loads every run. Updates flow automatically,
  but there's no real "new skill", and the base must always find and merge
  it.
- **B. Full generated skill; the base only births and updates it.**
  (chosen) Matches the intent, readable and editable by the developer,
  regeneration is deterministic from stored answers.
- C. One skill that rewrites itself. Installer updates would clobber the
  personalization.

**Website runtime**
- **Go single binary for CLI + server** (chosen): author's preference, no
  runtime to install, light.
- Python stdlib: zero install on most Macs, but keeping a second
  implementation as fallback isn't worth it in v1; build-from-source covers
  machines that block prebuilt binaries.
- Static files without a server: progress would live only in the browser,
  and Claude couldn't read where the developer is.

**Code in the course**
- Claude retypes the code: costs tokens and can drift from what was
  verified.
- **References resolved from the verified commits** (chosen).

## 14. Calls Claude made (please check)

1. Names: repo `shifu`, base `shifu-setup`, personal skill `shifu`, binary
   `shifu`, data `~/.shifu`. "Shifu" = master/teacher, same root as the
   Indonesian "suhu".
2. Go everywhere, no Python fallback; build from source if the prebuilt
   binary can't run.
3. Plan mode is in v1 (birth decides per repo whether Claude may write
   code).
4. No automatic per-commit checks; `/shifu verify` exists for plan mode and
   on request.
5. Default push habit when the developer has none: push after every commit;
   PR at the end.
6. Default commit convention when the repo shows none: Conventional
   Commits.
7. Multi-repo tasks supported in the data model and workflow (one reference
   clone per repo, each module tagged with its repo); birth records how
   repos depend on each other.
8. Courses split at ~8 commits.
9. Reference = local clone, not a worktree; kept until `/shifu done`
   (answer key), then removed after asking.
10. Guard hook while `/shifu` runs, so "never touch the developer's repo"
    is enforced, not just promised.

## 15. Left to the builder

Exact directive grammar; default port; search implementation; autostart
details per OS; welcome page content; the split between detection and
questions inside each playbook.
