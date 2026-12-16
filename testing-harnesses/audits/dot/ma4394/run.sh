#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4394/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4394/src ma4394/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
python3 ma4392/generate.py owner-df117118/upstream/zeros3.go ma4394/src/zeros3.go
python3 ma4394/generate.py ma4394/src/zeros3.go
cp ma4394/check.go ma4394/src/shape_test.go
cd ma4394/src;gofmt -w zeros3.go shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go)"
for p in focus race;do
 args=();testname=TestMA4394RealTierRefold;if [[ "$p" == race ]];then args+=(-race);else testname="TestMA4394RealTierRefold/depth4";fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run "$testname" -v zeros3.go shape_test.go
done
printf '0\n' >../run.exit
