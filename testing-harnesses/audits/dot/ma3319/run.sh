#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3319/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3306/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p ma3319/{src,tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3319/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3319/src/;done
python3 ma3319/generate.py "$owner" ma3319/src/zeros3.go
cp ma3319/ma3319_test.go ma3319/src/audit_authority_projection_test.go
cd ma3319/src
gofmt -w zeros3.go audit_authority_projection_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_authority_projection_test.go);$GOMAXPROCS"
targets='^(TestMA3319(SignedClassificationCompatibility|ClassEchoValidation)|TestDF99AuthorityPartition(Mixed|ConflictAndFailure))$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=270s
run_phase race ../raw/race.log go test -short -race -v -run "$targets" -count=1 -timeout=330s
for p in focus race;do test "$(grep -c 'MA3319 exact' "../raw/$p.log")" = 5;done
printf '0\n' >../run.exit
