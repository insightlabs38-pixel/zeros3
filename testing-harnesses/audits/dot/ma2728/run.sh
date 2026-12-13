#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..180};do
  [[ ! -f ma2726/run.exit ]] || break
  sleep 10
done
test "$(cat ma2726/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2728/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2728/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
gofmt -w ma2728/repack_macro_test.go
for arm in stock views;do
 if [ "$arm" = stock ]; then base=ma2709; else base=ma2726;fi
 src="$r/$base/src/zeros3.go"
 test "$(git hash-object "$src")" = "$(cat "$base/raw/engine.blob")"
 for f in "$r"/ma2709/src/{go.mod,*_test.go};do ln -sf "$f" "ma2728/$arm/";done
 cp "$src" "ma2728/$arm/zeros3.go"
 cp ma2728/repack_macro_test.go "ma2728/$arm/"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "ma2728/$arm/zeros3.go" ma2728/repack_macro_test.go "$base/raw/engine.blob");$GOMAXPROCS"
 (cd "ma2728/$arm"; run_phase "$arm-build" "../raw/$arm-build.log" go test -c -o "../tmp/$arm-runner" .)
done
sha256sum ma2728/tmp/{stock,views}-runner >ma2728/raw/runner.sha256
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2728/raw/runner.sha256 ma2728/repack_macro_test.go ma2728/run.sh);$GOMAXPROCS"
run_phase paired ma2728/raw/paired.log bash -c '
 set -euo pipefail
 for w in 1 4;do
  for i in {0..5};do
   if ((i%2==0));then arms=(stock views);else arms=(views stock);fi
   for arm in "${arms[@]}";do
    env MA2728_ARM="$arm" MA2728_PAIR="$i" ZEROS3_MAINT_WORKERS="$w" "ma2728/tmp/$arm-runner" -test.v -test.run "^TestMA2728PackBatchMacro$" -test.timeout=90s
   done
  done
 done
 '
printf '0\n' >ma2728/run.exit
