#!/bin/sh
set -eu
mkdir -p .build/logs
export SSRF_WHITELIST=127.0.0.1
export LEARNMIND_ADDR=127.0.0.1:18097 LEARNMIND_LOCAL_MAIL=1
test_data=$(mktemp -d "$PWD/.build/browser-XXXXXX")
cleanup() {
    for pid in "${server:-}" "${model:-}"; do
        [ -n "$pid" ] || continue
        kill "$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
    done
    rm -rf -- "$test_data"
}
server=
model=
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
export LEARNMIND_DATA="$test_data"
python3 scripts/model_fixture.py >.build/logs/browser-model.log 2>&1 &
model=$!
bin/learnmind-server >.build/logs/browser-server.log 2>&1 &
server=$!
cd frontend
node node_modules/@playwright/test/cli.js test "$@"
