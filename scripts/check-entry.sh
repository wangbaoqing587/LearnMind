#!/bin/sh
set -eu

# A valid signature alone cannot distinguish the server from the Wails client.
binary=$1
expected="learnmind/cmd/$2"
actual=$(go version -m "$binary" | awk '$1 == "path" {print $2}')
if [ "$actual" != "$expected" ]; then
    printf '构建入口错误，%s 应为 %s，实际为 %s\n' "$binary" "$expected" "${actual:-未知}" >&2
    exit 1
fi
