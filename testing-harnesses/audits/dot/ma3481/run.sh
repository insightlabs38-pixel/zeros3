#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3454/run.exit)" = 0
test "$(cat ma3470/run.exit)" = 0
test ! -f ma3481/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2250000000 --age-hours .75 >&2
bash ma3434/prepare.sh && bash ma3446/prepare.sh >ma3481/archive-setup.log 2>&1
. ./run-tools/run_phase.sh
mkdir -p ma3481/{src,tmp,raw}
test "$(cat ma3382/run.exit)" = 0; cp ma3382/raw/owner.log ma3481/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3481/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3481/src/;done
python3 ma3481/generate.py ma3382/upstream/zeros3.go ma3481/src/zeros3.go
cp ma3481/ma3481_test.go ma3481/src/audit_prefetch_scratch_test.go
cd ma3481/src
export MA3481_CMAKE="$r/ma3446/fixture" MA3481_CURL="$r/ma3434/fixture"
gofmt -w zeros3.go audit_prefetch_scratch_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json ../../ma3434/SHA256SUMS ../../ma3446/SHA256SUMS zeros3.go audit_prefetch_scratch_test.go);$GOMAXPROCS"
targets='^(TestMA3481(WholePricingReuse|PricingCodecState|RawPricingCost))$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3481_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=420s
for p in focus race;do test "$(grep -c 'MA3481 exact' "../raw/$p.log")" = 3;done
printf '0\n' >../run.exit
