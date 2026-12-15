#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr912/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3335/run.exit)" = 0
test "$(cat lr908/run.exit)" = 0
owner=ma3335/upstream/zeros3.go
test "$(git hash-object "$owner")" = cb73ae26516bdb211defa9fbf6a6aaee7f7b907b
mkdir -p lr912/{raw,tmp,testtmp,stock,direct}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2250000000 --age-hours .40
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr912/testtmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2800MiB GOFLAGS="-p=1 -buildvcs=false"
export LR907_IMG="$r/lr912/inputs"
python3 lr904/verify.py
bash ma3349/fetch.sh
python3 lr912/inputs.py
python3 lr912/stage.go.py
for variant in stock direct;do
 for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "lr912/$variant/";done
 python3 lr908/generate.py "$owner" "lr912/$variant/zeros3.go" "$variant"
 (
  cd "lr912/$variant"
  gofmt -w zeros3.go audit_rotated_gate_test.go
  export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_rotated_gate_test.go ../run.sh);$GOMAXPROCS"
  if [[ ! -x ../tmp/test-$variant ]]; then rm -f "../raw/build-$variant.log.build-$variant.sha256";fi
  run_phase "build-$variant" "../raw/build-$variant.log" go test -c -o "../tmp/test-$variant"
 )
done
cd lr912
export AUDIT_INPUT_KEY="$(go version);$(sha256sum tmp/test-* raw/input.json);$GOMAXPROCS"
for i in 0 1 2;do
  arms="stock direct direct stock"
  if (( i%2 ));then arms="direct stock stock direct";fi
  s=0
  for variant in $arms;do
    mode=0;if [[ "$variant" == direct ]];then mode=1;fi
    name="$i-$s-$variant"
    run_phase "pair-$name" "raw/$name.log" env LR912_DIRECT="$mode" "tmp/test-$variant" -test.short -test.v -test.run '^TestLR912RotatedCDC$' -test.count=1 -test.timeout=210s
    test "$(grep -c 'LR912 exact' "raw/$name.log")" = 7
    s=$((s+1))
  done
done
cd direct
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_rotated_gate_test.go ../raw/input.json);$GOMAXPROCS"
run_phase race ../raw/race.log env LR912_DIRECT=1 go test -short -race -v -run '^TestLR912RotatedCDC$' -count=1 -timeout=280s
test "$(grep -c 'LR912 exact' ../raw/race.log)" = 7
printf '0\n' >../run.exit
