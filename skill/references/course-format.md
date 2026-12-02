# Writing a course

A course is `course.md` in the project folder (`<shifu home>/projects/<id>/course.md`).
`shifu project compile` checks it and builds the page; fix every issue it reports. In build
mode you never type code into the course: `@code` lines pull the exact code from the reference
commits, so what the developer copies is what you verified.

## What makes a good course

The developer will copy the code. What they cannot copy is understanding, so that is what the
course is for. When they finish, they must be able to answer "why did you do it this way?" for
every line.

- **Why is the heart of every step.** Give the reason a reviewer would accept: the evidence in
  this codebase ("the repo already does this in `FeedViewModel.kt`"), the trade-off against the
  obvious alternative, and what breaks if you skip it. Two to five sentences. Never restate What.
- **One idea per step.** Split by concept, not by file. A step that changes three files for one
  reason is one step; one file changed for two reasons is two steps. Keep a step under about 60
  changed lines; split larger ones.
- **Check is observable.** A command and what passing looks like, or exactly what to see on the
  screen. Never "make sure it works".
- **Watch out is concrete.** The one mistake people make here, and its symptom.
- **Commit boundaries are lessons too.** Say why the commit sits exactly there: it compiles, its
  tests pass, and a reviewer can read it alone.
- **Write in the developer's language** (profile), in their tone. Code, identifiers, commands,
  commit messages and PR titles stay in the repo's language.
- **Concepts:** tag the ideas a step teaches. Reuse ids from `shifu concepts list`; define new ones
  under `# Concepts`. With depth `adaptive`, explain a concept fully the first time and link it
  afterwards.

## Structure

```text
---                                frontmatter (YAML)
# Overview                         required
# Setup                            required
# Module: <title>                  one per commit, in commit order, at least one
  @repo <name>                     optional, default: first repo
  <goal of this commit>
  ## Step: <title>                 at least one
    ### What                       required
    ### Why                        required
    ### Check                      optional (### Verify also works)
    ### Watch out                  optional
  ## Commit                        required, after the steps
    @push now | @push later        required
    @message <subject>             plan mode only (build mode rejects it: the subject
                                   comes from the verified reference commit)
    ### Why here                   required
    ### Push                       optional: why push now or later
  ## Reviewer asks                 optional
    ### <question>                 one per question, answer below it
# Pull request: <title>            optional
# Practice                         required when practice: true
  ## Quiz: <question>              options as - [x] right / - [ ] wrong, exactly one right
    ### Explain                    required
  ## Essay: <question>
    ### Key points                 bullets, required
    ### Model answer               required
# Concepts                         optional
  ## <id>: <Title>                 id: lowercase letters, digits, dashes
```

Frontmatter:

```yaml
title: Show the login error under the password field
mode: build            # build or plan
language: en           # course language from the profile
practice: false        # true when the developer asked for code-review practice
repos:
  - name: app          # as in the profile
    base: main         # branch the work starts from
    branch: feat/login-inline-error   # branch the developer creates, per the profile pattern
```

## Directives

Each directive sits on its own line, outside code fences. Headings and directives stay exactly as
shown, in English; only the text under them is in the developer's language. Wherever a directive
sits inside a step, its code is shown between What and Why, in directive order.

| Directive | Where | Meaning |
|---|---|---|
| `@code <path>` | step, build mode | Show every change to `<path>` in this module's commit: a new file in full, a modified file as its diff hunks, a renamed file as `git mv` plus its changes. |
| `@code <path>#<n>` | step, build mode | Show only hunk `n` (1-based, from `shifu project outline`) of that file. Use it to spread one file's changes over several steps. |
| `@generated <path>` | step, build mode | A binary, or a text file a tool generates (a lockfile such as `package-lock.json` or `go.sum`). It covers the whole file, hunks included. The step must contain the command that produces it; it is never pasted. |
| `@delete <path>` | step | The commit deletes this file; the page shows `git rm`. |
| `@file <path>` | step, plan mode | The next fenced block is the whole new file. |
| `@edit <path>` | step, plan mode | The next two fenced blocks are the text to find and its replacement. |
| `@concepts a, b` | step | Concept ids this step teaches. |
| `@screen <file> <caption>` | Overview, Setup | A screenshot from the project's `assets/` folder. |
| `@repo <name>` | module | The repo this module's commit belongs to (multi-repo tasks). |
| `@push now` / `@push later` | commit | Push after this commit or not. The last module of each repo must push. |
| `@message <subject>` | commit, plan mode | The commit subject (required in plan mode, rejected in build mode). |

Build-mode rules the compiler enforces: modules map one-to-one to the reference commits of their
repo, in order; every hunk of every commit is shown exactly once (a file-level `@code` covers all
its hunks); deleted files need `@delete`; binary files need `@generated`.

## Example (build mode)

````markdown
---
title: Show the login error under the password field
mode: build
language: en
practice: true
repos:
  - name: app
    base: main
    branch: feat/login-inline-error
---

# Overview

When login fails, the app shows a toast for two seconds and then the reason is gone. We keep the
error **under the password field** until the user types again.

Acceptance: a wrong password shows "Wrong email or password" under the field; typing clears it.

Approach: the error becomes screen state owned by the ViewModel. Rejected: keeping the toast but
longer (still gone after rotation), and a dialog (blocks the form the user needs to fix).

@screen before.png Before: a toast, gone after two seconds
@screen after.png After: the error stays under the field

# Setup

```bash
git switch -c feat/login-inline-error 3f2a9c1
```

`3f2a9c1` is the commit this course was built on, so every step matches the code you see. If
`main` has moved on since, rebase onto it after the last step.

# Module: Model the error as screen state

The screen needs a place to keep the error before anything can set it.

## Step: Add LoginUiState

### What

Create `LoginUiState`, one immutable object that describes everything the login screen shows.

@code app/src/main/java/com/example/login/LoginUiState.kt

### Why

The repo already renders every screen from one state object (see `FeedUiState.kt`), so a
reviewer expects the same here. `passwordError` is nullable: "no error" is `null`, and the default
value keeps every existing call site compiling.

### Watch out

Keep `val`, not `var`: a mutable field lets the UI change state behind the ViewModel's back.

@concepts ui-state

## Commit

@push now

### Why here

The new type compiles on its own and nothing uses it yet, so this commit cannot break the app.

### Push

The first push creates the branch on the remote, so CI starts checking early.

# Module: Set the error in the ViewModel

## Step: Hold the error in a StateFlow

### What

Add `passwordError`, set it when login fails and clear it when the password changes.

@code app/src/main/java/com/example/login/LoginViewModel.kt
@code app/src/test/java/com/example/login/LoginViewModelTest.kt

### Why

`StateFlow` always has a current value, so the error survives rotation where a toast is lost.
Clearing it in `onPasswordChange` makes the message helpful instead of nagging.

### Check

```bash
./gradlew :app:testDebugUnitTest --tests "*LoginViewModelTest*"
```

All tests pass.

@concepts stateflow

## Commit

@push now

### Why here

Logic and its test land together, so the commit is green and explains itself.

## Reviewer asks

### Why not a one-shot event, like the toast was?

The error is state, not an event: it must survive rotation and stay until the user acts.

# Pull request: Show the login error under the password field

Replaces the login failure toast with an inline error under the password field. Tested with
`LoginViewModelTest` and on an emulator (screenshots in the description).

# Practice

## Quiz: Why does the error live in a StateFlow instead of a one-shot event?

- [ ] Events are slower to deliver
- [x] It must survive rotation and stay until the user acts
- [ ] Toasts cannot show error messages

### Explain

State is re-rendered after rotation; an event is consumed once and gone.

## Essay: Where do you clear the error, and why there?

### Key points

- In `onPasswordChange`, the user's first corrective action
- Not on a timer or on every recomposition

### Model answer

In `onPasswordChange`, because typing is when the user starts fixing the problem.

# Concepts

## ui-state: UI state

One immutable object that fully describes what a screen shows.

## stateflow: StateFlow

A hot flow that always holds a current value; new collectors get it immediately.
````

## Plan mode

When the repo's mode is `plan`, there are no reference commits. Use `@file` and `@edit` with
fenced blocks copied exactly from the base (`git show origin/<base>:<path>`), add `@message` to
every commit, and say in the Overview that the steps are not pre-verified and how the developer
can check them (`/shifu verify`). Compile with `--repo-path <repo>=<path>` so every find block is
checked to occur exactly once at that point.

````markdown
## Step: Make the greeting polite

### What

Replace the greeting text.

@edit app/src/main/kotlin/Greeting.kt

```kotlin
fun greeting(name: String) = "Hi $name"
```

```kotlin
fun greeting(name: String) = "Welcome, ${name.trim()}"
```

### Why

...
````
