#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
for ((i=0;i<230;i++));do
 if grep -qx PASS raw/cursor/cursor.3.cursor.log 2>/dev/null;then break;fi
 if grep -qE 'Traceback|FAIL|Error|^@@' raw/cursor-run.log;then exit 3;fi
 sleep 2
done
grep -qx PASS raw/cursor/cursor.3.cursor.log
mkdir -p variants/selected full
python3 code/piece-cursor.py variants/combined/zeros3.go variants/selected/zeros3.go
gofmt -w variants/selected/zeros3.go
git -C "$repo" archive "$pin" | tar -xf - -C full
cp variants/selected/zeros3.go full/
cp code/{body_test,piece_cursor_test,signed_body_test}.go full/
(
 cd full
 go test -v -count=1 -timeout 8m -run '^(TestMA44.*|TestB9MixedLegacyAndGrouped|TestB9GroupedLifecycle|TestAuthorityMalformedRecordsAndEnvelopes|TestAuthorityDeltaLifecycleAndReclaim|TestAuthorityObjectRepairPreservesRecordUntilExactReplacement)$' .
 go test -race -count=1 -timeout 8m -run '^(TestMA44Exact|TestMA44PieceCursor|TestB9ConcurrentGrouped)$' .
 go build -trimpath -o ../tmp/ma44-engine zeros3.go
 sha256sum zeros3.go
)>raw/qualify.log 2>&1
