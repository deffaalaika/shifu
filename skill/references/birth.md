# Birth: generating the personal skill

Follow the steps in order. Save to `~/.shifu/profile/answers.json` after every interview
section (steps 2 to 6), so the developer can stop and resume.

## 0. Say what will happen

Tell the developer, in their language and in at most four lines: you will look at their machine
and repos, ask a few batches of questions (about ten minutes), import any old notes they want to
keep, and then create their personal `/shifu`. They can stop at any time and continue later with
`/shifu-setup`.

## 1. Detect

```bash
shifu doctor
shifu detect env
```

- `doctor` must report `homeWritable: true`; if not, stop and show the error.
- Keep the `detect env` result: JDK, Android SDK, AVDs, connected devices, Xcode, Node, Go,
  Python, Docker, an existing `~/.claude/CLAUDE.md`, installed skills. If `~/.claude/CLAUDE.md`
  exists, read it: it already states many of the developer's rules (pushing, commit attribution,
  verification habits). Use it to pre-fill answers, and quote the line you took each default
  from.
- If another installed skill carries the developer's knowledge (for example an Android field
  notes skill), note its name; the lessons step can reference it.

## 2. You

Ask the "You" section of `references/interview.md`. Save.

## 3. Rules

Ask the "Rules" section. Save.

## 4. Repos

1. Ask which folders they work in. Offer candidates you can find read-only, for example:
   ```bash
   find ~/AndroidStudioProjects ~/Projects ~/Developer ~/code ~/work -maxdepth 3 -name .git -type d 2>/dev/null
   ```
2. For each repo they pick, run `shifu detect repo <path>`.
3. Read what the team wrote down: `README*`, `CLAUDE.md`, `AGENTS.md`, `CONTRIBUTING.md`, the PR
   template, and two or three representative source files of one existing feature (the UI, its
   state holder, its data source and their tests). You are learning how this codebase is really
   written.
4. Show a short summary per repo (stack, modules, test and lint tools, CI, base branch, commit
   style, build files to copy, proposed commands) and ask the "Repos" questions.
5. Write `~/.shifu/profile/repos/<name>.md` using the template in `references/interview.md`.
   Every convention you list must point to a real file as its example.
6. Add the repo to answers.json. Save.

## 5. Git and team

Ask the "Git and team" section, pre-filled from the repos' commit styles and branch prefixes.
Save.

## 6. Lessons

Ask the "Lessons" section. If they paste or point to old prompts, tutorials or notes (for
example a prompt they used before to get "a tutorial without vibe coding"), read them fully and
distill durable lessons into `~/.shifu/profile/lessons.md` in the format of
`references/interview.md`. Show the distilled list; write it only after they confirm. Save.

## 7. Website

Ask the "Website" section. Check the port is free:

```bash
lsof -nP -iTCP:<port> -sTCP:LISTEN
```

Save. If they want the terminal command, add it to their shell's startup file (`~/.zshrc` for
zsh, `~/.bashrc` for bash; see `echo $SHELL`), unless a `shifu-open` alias is already there:

```bash
alias shifu-open='"$HOME/.claude/skills/shifu-setup/bin/shifu" open --port <port>'
```

It works in new terminals, or after `source ~/.zshrc`.

## 8. Check the answers

```bash
shifu profile check
```

Fix every problem it lists (re-ask only what you cannot fix yourself) until it prints
`"ok": true`. The schema is in `references/answers.md`.

## 9. Render the personal skill

```bash
shifu skill render
```

Show the files it wrote. Do not edit them by hand.

## 10. Claude Code settings (ask first)

Course files are written under `~/.shifu`. Without permission, Claude Code asks before every
write there. Offer to allow it once:

```bash
shifu claude-settings add-dir ~/.shifu
```

Run it only after they agree. It keeps a backup of their settings.

## 11. Welcome page

```bash
shifu up --port <port>
shifu project welcome
```

Give them the URL. If they chose to open the browser automatically, run `shifu open --port <port>`.
The website runs only while a page of it is open: it stops on its own 30 minutes after the last
one closes, nothing starts at login, and `/shifu open` brings it back.

## 12. Baseline check (ask first, takes minutes)

For each repo with a test command, offer to run it once in that repo, read-only, to prove the
commands work. Use only check tasks, never source-changing ones (`*Format`, `*Apply`,
auto-correct). Record the outcome and duration in the repo notes, then `shifu skill render`
again.

## 13. Finish

Tell the developer, briefly:
- To start a task: open Claude Code in the repo and type `/shifu <the task or user story>`.
- If `/shifu` does not appear yet, start a new Claude Code session.
- The website address, that `shifu-open` (if they took it) or `/shifu open` opens it any time,
  and that `/shifu-setup update` refreshes the skill after updating shifu.
- `custom.md` in `~/.claude/skills/shifu/` is theirs to edit; it is never overwritten.

---

## Update

Run after installing a newer base (`get-shifu.sh --force`):

```bash
shifu profile check
shifu skill render
```

Then `shifu down`, so the next course or `/shifu open` starts the website on the new binary.
Summarize what changed (new base version, files rewritten). Answers,
lessons, repo notes and `custom.md` are kept.

## Edit

`/shifu-setup edit <section>` with section one of `you`, `rules`, `repos`, `git`, `lessons`,
`website`: load answers.json, ask only that section with the current values as defaults, save,
then `shifu profile check` and `shifu skill render`.

- After `edit website`: if the port changed, update `--port` in the `shifu-open` line of their
  shell's startup file.
- After `edit rules`: if `rules.aiWritesCode` changed, ask whether every repo's `mode` should
  follow it (`no` is plan, `yes` is build). The repos' modes are what the skill acts on.

## Add a repo

`/shifu-setup add-repo <path>`: steps 4.2 to 4.6 for that repo, then `shifu profile check` and
`shifu skill render`.
