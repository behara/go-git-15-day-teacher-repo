# 15-Day Git + Go Web Development Teacher Repository

This repository is a teacher kit for a **15-day, 1-hour-per-day bootcamp** covering Git, pipelines, Git rebase, Go from basics to advanced, Go web development with Docker, and observability.

## How to use this repo as a teacher

- Use `days/day-XX-*` for daily teaching notes, demos, and hands-on exercises.
- Use `checkpoints/day-XX` as the expected project state for that day.
- Use Git tags `day-01` through `day-15` to move through the course incrementally.
- Students build one project across the course: **TaskFlow API**, a Go web service with Docker, CI, Postgres, auth, tests, and observability.

## Suggested teaching rhythm for each 1-hour class

1. 10 minutes: concept and context
2. 15 minutes: teacher demo
3. 25 minutes: student hands-on
4. 10 minutes: student demo, recap, and homework

## Daily map

| Day | Topic | Build outcome |
|---:|---|---|
| 1 | Git foundations and collaboration | Create repo, make commits, resolve a simple conflict, use feature branch |
| 2 | Pipelines and quality gates | Add workflow that runs gofmt, go test, go build, docker build |
| 3 | Go setup and language basics | Build CLI task model and first unit tests |
| 4 | Structs, interfaces and composition | Refactor task service behind repository interface |
| 5 | Concurrency and context | Add concurrent background stats worker with cancellation |
| 6 | HTTP server basics | Expose CRUD HTTP endpoints for tasks |
| 7 | Web API design and validation | Add validation, middleware, structured error responses |
| 8 | Persistence with PostgreSQL | Persist tasks in Postgres with migrations |
| 9 | Docker for Go web apps | Containerize API and Postgres, run locally with compose |
| 10 | Auth and security basics | Add simple token auth and protected task routes |
| 11 | Testing strategy | Add unit plus HTTP integration tests |
| 12 | Observability basics | Add structured logs, /metrics, trace IDs |
| 13 | Production readiness | Add graceful shutdown and health endpoints |
| 14 | Advanced Git rebase workshop | Clean messy branch history and recover from mistakes |
| 15 | Capstone demo day | Students demo API, Docker, CI, observability and Git workflow |

## Quick start

```bash
go test ./...
go run ./cmd/api
```

With Docker:

```bash
docker compose up --build
```

API examples:

```bash
curl http://localhost:8080/healthz
curl -X POST http://localhost:8080/tasks -H 'Content-Type: application/json' -d '{"title":"learn go"}'
curl http://localhost:8080/tasks
```
