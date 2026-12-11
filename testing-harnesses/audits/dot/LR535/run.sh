#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
if [ "$(df -B1 . | awk 'NR==2{print $4}')" -lt 1450000000 ]; then python3 maintenance-0044/cache_trim.py "$d/cache"; fi
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/lr535/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false"
. ./recovery-df67/audit/run-tools/run_phase.sh
base="$PWD/recovery-df7374/src"; test "$(git hash-object "$base/zeros3.go")" = e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" lr535/src/; done
cp "$base/zeros3.go" lr535/src/
cp lr535/lr535_test.go lr532/lr532_test.go ma1625/ma1625_test.go lr535/src/
python3 ma1625/generate.py lr535/src/zeros3.go
python3 lr532/generate.py lr535/src/zeros3.go
gofmt -w lr535/src/{zeros3.go,lr532_test.go,lr535_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr535/src/{zeros3.go,lr532_test.go,lr535_test.go,ma1625_test.go})"
(cd lr535/src; run_phase native ../raw/native.log go test -short -v -run '^TestLR535RepackBudgetOracle$' -count=1 -timeout=180s)
test "$(grep -c 'LR535 row' lr535/raw/native.log)" = 14
printf '0\n' >lr535/run.exit
