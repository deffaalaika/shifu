# Backend playbook

Services, APIs and jobs. The repo's own way always wins: read the repo notes first.

## Read the project first

- Entry points (server main, routes or controllers, jobs), the layering (handler, service,
  repository), configuration (env files, config classes) and how errors are returned.
- Data: ORM or SQL, migrations folder and tool, the local database the repo uses for development.
- Find one existing endpoint or job with tests and copy its shape. Name it in the course.

## Build and test (in the reference clone)

- Use the repo's commands: `npm test`, `go test ./...`, `pytest`, `./gradlew test`, `mvn test`,
  `make test`. Prefer targeted runs for the code you touched, then the full suite once at the end.
- Untracked config (`.env`, `local.env`) comes from the profile's copy list. Never put real
  secrets in a course.
- Migrations: run them only against a local or disposable database. Never against shared,
  staging or production databases.

## Run and observe

- Start the service the way the repo documents (`npm run dev`, `go run ./cmd/api`,
  `docker compose up`), in the background, and stop it when done.
- Exercise the change with `curl` (or the repo's HTTP files) and keep the request and the
  response as evidence. Show them in the Check of the step.
- Logs: read the service output for errors and warnings caused by the change.

## Never in the course

Temporary logging, debug endpoints, local config edits, generated build output.

## Explaining backend choices

Reviewers ask about: input validation and error responses, transactions and consistency, N+1
queries and indexes, idempotency and retries, backwards compatibility of APIs and migrations,
logging without leaking personal data, and what the tests prove.
