#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3079/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3079/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3079/src/;done
test ! -L ma3079/src/zeros3.go
test "$(cat ma3072/run.exit)" = 0
test "$(cat ma3077/run.exit)" = 0
python3 ma3069/apply.py ma3062/src/zeros3.go ma3079/tmp/base.go
python3 ma3079/generate.py ma3079/tmp/base.go ma3079/src/zeros3.go
cp ma3069/view_test.go ma3079/src/audit_view_test.go
cp ma3079/fill_test.go ma3079/src/audit_fill_test.go
gofmt -w ma3079/src/{zeros3,audit_view_test,audit_fill_test}.go
cd ma3079/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_view_test.go audit_fill_test.go);$GOMAXPROCS"
run_phase timing ../raw/timing.log go test -short -v -run '^TestMA3079' -timeout=850s -count=1
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3079' -timeout=960s -count=1
for p in timing race;do
 grep -q 'MA3079 exact signed bursts=768' "../raw/$p.log"
 grep -q 'MA3079 exact checked collisions and single failing leader' "../raw/$p.log"
done
printf '0\n' >../run.exit
