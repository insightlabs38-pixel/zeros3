#!/bin/bash
# verify_patches.sh CLEAN OUT: in a disposable worktree CLEAN (detached at e8e86c5 with all patches/*.patch applied)
# run the verification commands of patches/MANIFEST.md one at a time; results go to OUT/verify.log.
set -u
CLEAN=$1; OUT=$2; mkdir -p "$OUT"; L=$OUT/verify.log; : > "$L"
step() { echo "== $(date -u +%FT%TZ) $*" >> "$L"; ( "$@" ) >> "$L" 2>&1; echo "exit $?" >> "$L"; }
cd "$CLEAN"
step gofmt -l . testing-harnesses
step go vet .
step go vet -tags b8bench .
step bash -c 'cd testing-harnesses && go test -count=1 ./harness/t1run'
step go test -count=1 -run '^(TestFB08NativeWireSelection|TestDF27OnlineOptimizeChurn|TestDF27ShutdownDuringSlice|FuzzXDeltaEnvelope)$' -v .
step go test -race -count=1 -run '^TestFB08NativeWireSelection$' -v .
# P1+P2: the documented fast lane with the refreshed costs, then the guard against the old cost file
export VALIDATE_LOG_DIR=$OUT/vlog; mkdir -p $VALIDATE_LOG_DIR
step bash -c 'cd testing-harnesses && go build -o '"$OUT"'/t1run ./harness/t1run'
step "$OUT/t1run" -mode normal -fast 1 -fresh -evidence "$OUT/t1-fast-patched.json"
git -C "$CLEAN" show e8e86c5:testing-harnesses/z4/t1/costs-normal.json > "$OUT/costs-stale.json"
step "$OUT/t1run" -mode normal -fast 1 -fresh -costs "$OUT/costs-stale.json" -evidence "$OUT/t1-fast-stale-guard.json"
echo "== $(date -u +%FT%TZ) done" >> "$L"
