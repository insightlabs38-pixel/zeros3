#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3382/run.exit)" = 0
test ! -f ma3548/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2250000000 --age-hours .75 >&2
bash ma3434/prepare.sh && bash ma3446/prepare.sh
. ./run-tools/run_phase.sh
mkdir -p ma3548/{src,tmp,raw}
test "$(cat ma3382/run.exit)" = 0; cp ma3382/raw/owner.log ma3548/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3548/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local MA3548_CURL="$r/ma3434/fixture" MA3548_CMAKE="$r/ma3446/fixture" GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3548/src/;done
python3 ma3548/generate.py ma3382/upstream/zeros3.go ma3548/src/zeros3.go
cp ma3548/ma3548_test.go ma3548/src/audit_prefetch_scratch_test.go
cd ma3548/src
gofmt -w zeros3.go audit_prefetch_scratch_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_prefetch_scratch_test.go);$GOMAXPROCS"
targets='^(TestMA3548NativeAgeStorageTradeoff)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log env MA3548_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=280s
for p in focus race;do test "$(grep -c 'MA3548 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit
