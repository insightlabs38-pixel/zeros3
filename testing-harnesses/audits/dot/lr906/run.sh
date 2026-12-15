#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr906/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3306/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p lr906/{src,tmp,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr906/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr906/src/;done
python3 lr906/generate.py "$owner" lr906/src/zeros3.go
cp lr906/replay_test.go lr906/src/audit_peek_replay_test.go
cd lr906/src
gofmt -w zeros3.go audit_peek_replay_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_peek_replay_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestLR906NativeReplay$' -count=1 -timeout=240s
run_phase race ../raw/race.log env LR906_SHORT_LANE=1 go test -short -race -v -run '^TestLR906NativeReplay$' -count=1 -timeout=270s
test "$(grep -c 'LR906 exact' ../raw/focus.log)" = 2
test "$(grep -c 'LR906 exact' ../raw/race.log)" = 2
test "$(grep -c 'LR906 sample' ../raw/focus.log)" = 15
printf '0\n' >../run.exit
