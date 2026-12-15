#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma3382/run.exit)" = 0
test "$(cat ma3580/run.exit)" = 0
test "$(cat ma3584/run.exit)" = 0
bash ma3434/prepare.sh && bash ma3446/prepare.sh
export MA3586_curl="$PWD/ma3434/fixture" MA3586_cmake="$PWD/ma3446/fixture"
test ! -f ma3586/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3586/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3586/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$PWD"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3586/src/;done
python3 ma3586/generate.py ma3382/upstream/zeros3.go ma3586/src/zeros3.go
cp ma3586/ma3586_test.go ma3586/src/audit_release_prefix_assembly_test.go
cd ma3586/src
gofmt -w zeros3.go audit_release_prefix_assembly_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_release_prefix_assembly_test.go "$MA3586_curl"/curl-8.{19,20,21}.0.tar.gz "$MA3586_cmake"/cmake-4.3.{5,6}.tar.gz);$GOMAXPROCS"
targets='^TestMA3586PackedReleaseComposition$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log env MA3586_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=260s
for p in focus race;do test "$(grep -c 'MA3586 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit
