#!/usr/bin/env bash
set -euo pipefail
curl -s http://localhost:8080/healthz | jq .
curl -s -X POST http://localhost:8080/tasks -H 'Content-Type: application/json' -d '{"title":"demo task"}' | jq .
curl -s http://localhost:8080/tasks | jq .
