#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5460/out
mkdir -p "$out"
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
set +e
python studies/5460/reference.py fixtures/pypi4979/events.jsonl.gz > "$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/native-reference.exit";exit "$rc"
