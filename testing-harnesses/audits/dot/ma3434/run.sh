#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3432/run.exit)" = 0
test ! -f ma3434/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2250000000 --age-hours .75 >&2
bash ma3434/prepare.sh >ma3434/archive-setup.log 2>&1
. ./run-tools/run_phase.sh
mkdir -p ma3434/{src,tmp,raw}
test "$(cat ma3382/run.exit)" = 0; cp ma3382/raw/owner.log ma3434/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3434/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3434/src/;done
python3 ma3434/generate.py ma3382/upstream/zeros3.go ma3434/src/zeros3.go
cp ma3434/ma3434_test.go ma3434/src/audit_prefetch_scratch_test.go
cd ma3434/src
gofmt -w zeros3.go audit_prefetch_scratch_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json ../SHA256SUMS zeros3.go audit_prefetch_scratch_test.go);$GOMAXPROCS"
targets='^(TestMA3434ReleaseShortlist)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log env MA3434_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=280s
for p in focus race;do test "$(grep -c 'MA3434 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit
