#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
test "$(cat ma1627/run.exit)" = 0
if [ "$(df -B1 . | awk 'NR==2{print $4}')" -lt 1450000000 ]; then python3 maintenance-0044/cache_trim.py "$d/cache"; fi
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1629/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false"
. ./recovery-df67/audit/run-tools/run_phase.sh
base="$PWD/recovery-df7374/src"; test "$(git hash-object "$base/zeros3.go")" = e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma1629/src/;done
cp ma1627/src/zeros3.go ma1627/ma1298_test.go ma1627/ma1627_test.go ma1625/ma1625_test.go ma1629/src/
cd ma1629/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma1298_test.go ma1627_test.go ma1625_test.go)"
run_phase focus ../raw/native.log go test -short -v -run '^TestMA1627IntegratedPrune$' -count=1 -timeout=180s
test "$(grep -c 'MA1627 plan' ../raw/native.log)" = 28
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1627IntegratedPrune$' -count=1 -timeout=180s
test "$(grep -c 'MA1627 plan' ../raw/race.log)" = 28
printf '0\n' >../run.exit
