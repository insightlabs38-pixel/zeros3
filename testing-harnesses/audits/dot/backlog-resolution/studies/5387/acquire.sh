#!/usr/bin/env bash
set -euo pipefail
d=$(mktemp -d);trap 'rm -rf "$d"' EXIT
curl -fLsS --retry 2 --max-time 60 https://raw.githubusercontent.com/duckdb/duckdb/v1.4.2/src/storage/temporary_file_manager.cpp -o "$d/temporary_file_manager.cpp"
printf 'c5bfc17a4c796469d524d5f1b01b11527c7ee63ec3dd2234602579410affde20  %s\n' "$d/temporary_file_manager.cpp"|sha256sum -c -
