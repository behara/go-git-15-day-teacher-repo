# Day 2 Hands-on Exercise: Pipelines and quality gates

## Goal
Add workflow that runs gofmt, go test, go build, docker build.

## Steps
1. Start from the previous checkpoint or current branch.
2. Make the smallest working change.
3. Run the verification commands.
4. Commit with a clear message.
5. Prepare a short demo.

## Verification commands

```bash
gofmt -w .
go test ./...
go run ./cmd/api
```

For Docker days, also run:

```bash
docker compose up --build
```

## Student demo prompt
"Today I changed ___, I verified it using ___, and the next improvement would be ___."
