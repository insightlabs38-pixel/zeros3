#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3440/run.exit)" = 0
test ! -f ma3446/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2250000000 --age-hours .75 >&2
bash ma3446/prepare.sh >ma3446/archive-setup.log 2>&1
. ./run-tools/run_phase.sh
mkdir -p ma3446/{src,tmp,raw}
test "$(cat ma3382/run.exit)" = 0; cp ma3382/raw/owner.log ma3446/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3446/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3446/src/;done
python3 ma3446/generate.py ma3382/upstream/zeros3.go ma3446/src/zeros3.go
cp ma3446/ma3446_test.go ma3446/src/audit_prefetch_scratch_test.go
cd ma3446/src
export MA3446_CORPUS="$r/ma3446/fixture"
gofmt -w zeros3.go audit_prefetch_scratch_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json ../SHA256SUMS zeros3.go audit_prefetch_scratch_test.go);$GOMAXPROCS"
targets='^(TestMA3446(CMakeBackfill|SmallScore))$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log env MA3446_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=280s
for p in focus race;do test "$(grep -c 'MA3446 exact' "../raw/$p.log")" = 2;done
printf '0\n' >../run.exit
