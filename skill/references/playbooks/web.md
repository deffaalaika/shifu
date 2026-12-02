# Web playbook

Frontend apps. The repo's own way always wins: read the repo notes first.

## Read the project first

- Framework and router, state management, styling approach, component folder structure, and the
  test setup (Jest or Vitest, Testing Library, Playwright or Cypress).
- Find one existing component or page with tests and copy its shape.

## Build and test (in the reference clone)

- `npm ci` (or pnpm/yarn per the lockfile) once, then the repo's scripts: `npm test`,
  `npm run lint`, `npm run typecheck`, `npm run build`.
- Untracked config (`.env.local`) comes from the profile's copy list.

## Run and observe

- Start the dev server in the background (`npm run dev`), stop it when done.
- Screenshots, if the profile allows: with Playwright if the repo has it, otherwise headless
  Chrome: `chrome --headless=new --screenshot=<file> --window-size=1280,800 <url>`. Save them in
  the project's `assets/` as `before.png` and `after.png`.
- Check the browser console for errors the change introduced.

## Never in the course

Debug logging, local env edits, build output, lockfile churn the task did not need.

## Explaining web choices

Reviewers ask about: accessibility (semantic elements, labels, focus), loading and error states,
re-render cost, bundle size of new dependencies, and what the tests cover.
