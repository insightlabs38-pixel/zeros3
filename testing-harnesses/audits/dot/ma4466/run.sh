#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4466/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4466/src ma4466/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
cp owner-df117118/upstream/zeros3.go ma4466/src/zeros3.go
test "$(cat ma4448/run.exit)" = 0
test "$(cat ma4458/run.exit)" = 0
test "$(cat ma4460/run.exit)" = 0
test "$(cat ma4462/run.exit)" = 0
cp ma4462/src/shape_test.go ma4466/src/shape_test.go
cp ma4442/intervals.json ma4466/intervals.json
python3 ma4466/prepare.py ma4466/src/shape_test.go
cd ma4466/src;gofmt -w zeros3.go shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go ../intervals.json)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v zeros3.go shape_test.go
done
printf '0\n' >../run.exit
