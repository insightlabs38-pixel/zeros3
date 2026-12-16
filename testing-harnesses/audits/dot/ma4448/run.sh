#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4448/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4448/src ma4448/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
cp owner-df117118/upstream/zeros3.go ma4448/src/zeros3.go
cp ma4442/check.go ma4448/src/shape_test.go
cp ma4442/intervals.json ma4448/intervals.json
python3 ma4448/generate.py ma4448/src/shape_test.go
cd ma4448/src;gofmt -w zeros3.go shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go ../intervals.json)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v zeros3.go shape_test.go
done
printf '0\n' >../run.exit
