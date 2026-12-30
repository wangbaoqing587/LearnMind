#!/bin/sh
set -eu
mkdir -p .build/logs
export SSRF_WHITELIST=127.0.0.1
export LEARNMIND_TEST_API=http://127.0.0.1:18096/v1
export GOCACHE="$PWD/.build/cache"
python3 scripts/model_fixture.py >.build/logs/fixture.log 2>&1 &
model=$!
trap 'kill "$model" 2>/dev/null || true' EXIT
go test -v -count=1 -tags sqlite_fts5 ./internal/application/service ./internal/router "$@"

