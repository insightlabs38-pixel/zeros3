#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4468/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4468/src ma4468/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
test "$(cat ma4464/run.exit)" = 0
python3 ma4468/materialize.py "$tmp/fixture" >ma4468/raw/materialize.log
export MA4464_FIXTURE="$tmp/fixture"
export MA4464_FILES="$(cd "$MA4464_FIXTURE";sha256sum *.parquet)"
cp owner-df117118/upstream/zeros3.go ma4468/src/zeros3.go
sed -e "s/MA4464SignedBloomIntervals/MA4468WideBloomIntervals/g" -e "s/arrival-bloom-0-0.parquet/wide-dispersed.parquet/" -e "s/cluster-bloom-0-0.parquet/wide-clustered.parquet/" -e "s/MA4464 exact/MA4468 exact/g" ma4464/check.go >ma4468/src/shape_test.go
cd ma4468/src;gofmt -w zeros3.go shape_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go);$MA4464_FILES"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v zeros3.go shape_test.go
done
printf '0\n' >../run.exit
