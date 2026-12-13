#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat lr803/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr804/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr804/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" LR804_ROOT="$r"
sha256sum -c lr803/raw/references.sha256 >lr804/raw/refs.check
python3 lr804/capture_layout.py >lr804/tmp/layout.json
sha256sum lr804/tmp/layout.json >lr804/raw/layout.sha256
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" lr804/src/;done
cp "$source" lr804/src/zeros3.go
gofmt -w lr804/actual_layout_test.go
cp lr804/actual_layout_test.go lr803/pack_costs_test.go lr804/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr804/src/{zeros3.go,actual_layout_test.go,pack_costs_test.go} lr804/tmp/layout.json lr803/raw/archives.sha256 lr737/raw/archives.sha256);$GOMAXPROCS"
cd lr804/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR804(ActualFinalPackLayouts|DeadExtentCeiling)$' -count=1 -timeout=235s
printf '0\n' >../run.exit
