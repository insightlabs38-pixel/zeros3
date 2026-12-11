#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
if [ "$(df -B1 . | awk 'NR==2{print $4}')" -lt 1450000000 ]; then python3 maintenance-0044/cache_trim.py "$d/cache"; fi
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1628/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false"
. ./recovery-df67/audit/run-tools/run_phase.sh
base="$PWD/recovery-df7374/src"; test "$(git hash-object "$base/zeros3.go")" = e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5
onedir="$PWD/ma1628/src"
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" "$onedir/"; done
cp ma1628/ma1628_test.go ma1625/ma1625_test.go "$onedir/"
for arm in base candidate; do
 cp "$base/zeros3.go" "$onedir/"
 if [ "$arm" = candidate ]; then python3 ma1628/generate.py "$onedir/zeros3.go"; gofmt -w "$onedir/zeros3.go"; fi
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$onedir"/zeros3.go "$onedir"/ma1628_test.go "$onedir"/ma1625_test.go)"
 (cd "$onedir";run_phase "$arm" "../raw/$arm.log" go test -short -v -run '^Test(MA1628SegmentBatchAccounting|DF56OneBarrier)$' -count=1 -timeout=150s)
 test "$(grep -c 'MA1628 row' "ma1628/raw/$arm.log")" = 16
done
printf '0\n' >ma1628/run.exit
