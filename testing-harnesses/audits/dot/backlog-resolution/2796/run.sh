#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p out
G=/workspace/scratch/59970b1bf780/zs-go128rc1/go
export GOTOOLCHAIN=local GOPROXY=off GOCACHE=/workspace/scratch/59970b1bf780/zs-go128rc1/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
"$G/bin/go" version >out/go-version.txt
sha256sum "$G/bin/go" "$G/src/sync/counter.go" counter_test.go >out/inputs.sha256
set +e
"$G/bin/go" test -count=1 -v -run '^TestCounterTelemetry$' counter_test.go >out/panel.txt 2>&1
status=$?
set -e
echo "$status" >out/qualification.exit
exit "$status"
