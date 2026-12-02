# Generic playbook

For any repo without a specific playbook, and as the fallback for everything else.

## Find how the repo works

Read, in order: the repo notes, `README*`, `CONTRIBUTING*`, `Makefile`, package scripts, CI
workflow files (they show the exact commands the team trusts). Use those commands; do not invent
new ones. If you cannot find how to build or test, ask the developer once and record the answer
in the repo notes.

## Verify

- Run the build and the tests the CI runs, targeted to what you changed, at every commit.
- Run the program the way the README says and observe the change (output, files, screens).
- Keep evidence (command output, screenshots in the project's `assets/`) for the Check of each
  step.

## Never in the course

Anything added only to verify, local config edits, generated output.
