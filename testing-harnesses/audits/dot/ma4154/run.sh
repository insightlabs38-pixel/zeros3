#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat ma4132/run.exit)" = 0
test ! -f ma4154/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4154/{raw,tmp,src}
tmp="$(mktemp -d "$PWD/ma4154/tmp/ext4.XXXXXX")"; trap 'rm -rf -- "$tmp"' EXIT
export MA4132_ROOT="$PWD" TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
cp ma4132/frame_test.go ma4154/src/codec_test.go
cp ma4154/adapt_test.go ma4154/src/adapt_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma4154/src/*_test.go ma4106/manifest.json);$GOMAXPROCS"
targets='^TestMA4154AdaptiveModelFrameWidth$'
run_phase focus ma4154/raw/focus.log go test ma4154/src/codec_test.go ma4154/src/adapt_test.go -short -v -run "$targets" -count=1 -timeout=240s
run_phase race ma4154/raw/race.log go test -race ma4154/src/codec_test.go ma4154/src/adapt_test.go -short -v -run "$targets" -count=1 -timeout=320s
for p in focus race;do test "$(grep -c 'MA4154 exact' "ma4154/raw/$p.log")" = 3;done
printf '0\n' >ma4154/run.exit
