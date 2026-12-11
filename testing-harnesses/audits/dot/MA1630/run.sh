#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
if [ "$(df -B1 . | awk 'NR==2{print $4}')" -lt 1450000000 ]; then python3 maintenance-0044/cache_trim.py "$d/cache"; fi
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export GOTMPDIR="$tmp" TMPDIR="$PWD/ma1630/tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false"
. ./recovery-df67/audit/run-tools/run_phase.sh
base="$PWD/recovery-df7374/src"; test "$(git hash-object "$base/zeros3.go")" = e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma1630/src/; done
cp "$base/zeros3.go" ma1630/src/
cp ma1630/ma1630_test.go ma1625/ma1625_test.go ma1630/src/
python3 ma1630/generate.py ma1630/src/zeros3.go
gofmt -w ma1630/src/{zeros3.go,ma1630_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1630/src/{zeros3.go,ma1630_test.go,ma1625_test.go})"
(cd ma1630/src; run_phase native ../raw/native.log go test -short -v -run '^TestMA1630DryCollection$' -count=1 -timeout=180s)
test "$(grep -c 'MA1630 dry' ma1630/raw/native.log)" = 28
printf '0\n' >ma1630/run.exit
