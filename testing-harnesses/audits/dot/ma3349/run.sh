#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3349/run.exit || exit 0
test "$(cat ma3340/run.exit)" = 0
bash ma3349/fetch.sh
. ./run-tools/run_phase.sh
mkdir -p ma3349/{src,tmp,raw}
test "$(cat ma3335/run.exit)" = 0; cp ma3335/raw/owner.log ma3349/raw/owner.log
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3349/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3349/src/;done
python3 ma3340/generate.py ma3335/upstream/zeros3.go ma3349/src/zeros3.go
cp ma3349/ma3349_test.go ma3349/src/real_pack_encoder_test.go
cd ma3349/src
gofmt -w zeros3.go real_pack_encoder_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3335/owner-root.json zeros3.go real_pack_encoder_test.go);$GOMAXPROCS"
export MA3349_INPUT="$r/ma3349/inputs"
targets='^TestMA3349RealPackEncoder$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=230s
run_phase race ../raw/race.log env MA3349_RACE=1 go test -short -race -v -run "$targets" -count=1 -timeout=280s
for p in focus race;do test "$(grep -c 'MA3349 exact' "../raw/$p.log")" = 1;done
printf '0\n' >../run.exit
