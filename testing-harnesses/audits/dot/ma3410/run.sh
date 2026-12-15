#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3410/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p ma3410/{src,tmp,raw}
test "$(cat ma3382/run.exit)" = 0; test "$(cat ma3405/run.exit)" = 0; cp ma3382/raw/owner.log ma3410/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3410/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3410/src/;done
python3 ma3410/generate.py ma3382/upstream/zeros3.go ma3410/src/zeros3.go
cp ma3410/ma3410_test.go ma3410/src/audit_prefetch_scratch_test.go
cd ma3410/src
gofmt -w zeros3.go audit_prefetch_scratch_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_prefetch_scratch_test.go);$GOMAXPROCS"
targets='^(TestMA3410MixedSignedFollower)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log env MA3410_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=280s
for p in focus race;do test "$(grep -c 'MA3410 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit
