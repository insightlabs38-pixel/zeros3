#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4482/run.exit || exit 0
test "$(cat ma4480/run.exit)" = 0
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4464_FIXTURE="$root/ma4482/fixtures"
mkdir -p ma4482/{stock,scan,dispatch,raw}
test "$(git hash-object ma4482/parquet.thrift)" = e99c4619570506529a303f52bbe273ea84ad4b5e
test "$(sha256sum ma4482/fixtures/multigap.parquet|cut -d' ' -f1)" = 8f33773127b5b237250ab8262eea15214769c9f62274d91fd0fe36666460c7f6
for k in ma4472 ma4480;do test "$(git hash-object "$k/src/zeros3.go")" = "$(cat "$k/raw/engine.blob")";done
cp owner-df117118/upstream/zeros3.go ma4482/stock/zeros3.go
cp ma4472/src/zeros3.go ma4482/scan/zeros3.go
cp ma4480/src/zeros3.go ma4482/dispatch/zeros3.go
python3 ma4482/prepare.py ma4470/check.go ma4482/check.go
gofmt -w ma4482/check.go
for arm in stock scan dispatch;do
 cp "$root/ma4482/check.go" "$root/ma4482/$arm/shape_test.go"
 cd "$root/ma4482/$arm"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go "$MA4464_FIXTURE/multigap.parquet")"
 for p in focus race;do
  args=(); if [[ "$p" == race ]];then args+=(-race);fi
  run_phase "$arm-$p" "../raw/$arm-$p.log" go test "${args[@]}" -count=1 -run '^TestMA4482MultiGap$' -v zeros3.go shape_test.go
 done
done
for p in focus race;do
 a="$(grep -o 'MA4482 case=.*' "../raw/scan-$p.log")"
 b="$(grep -o 'MA4482 case=.*' "../raw/dispatch-$p.log")"
 test -n "$a";test "$a" = "$b"
done
printf '0\n' >../run.exit
