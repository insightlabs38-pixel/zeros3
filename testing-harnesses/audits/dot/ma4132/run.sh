#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(cat lr978/run.exit)" = 0
test ! -f ma4132/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4132/{raw,tmp}
tmp="$(mktemp -d "$PWD/ma4132/tmp/ext4.XXXXXX")"; trap 'rm -rf -- "$tmp"' EXIT
export MA4132_ROOT="$PWD" TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma4132/frame_test.go ma4106/manifest.json);$GOMAXPROCS"
run_phase focus ma4132/raw/focus.log go test ma4132/frame_test.go -short -v -count=1 -timeout=180s
run_phase race ma4132/raw/race.log go test -race ma4132/frame_test.go -short -v -count=1 -timeout=260s
for p in focus race;do test "$(grep -c 'MA4132 exact' "ma4132/raw/$p.log")" = 3;done
printf '0\n' >ma4132/run.exit
