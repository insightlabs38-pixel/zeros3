#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test "$(cat ma2723/run.exit)" = 0
test ! -f ma2723/paired.exit || exit 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2723/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
gofmt -w ma2723/paired_controls_test.go
cp ma2723/paired_controls_test.go ma2723/src/
cd ma2723/src
test "$(git hash-object zeros3.go)" = "$(cat ../raw/engine.blob)"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go {consolidate,stock_consolidate,paired_controls}_test.go);$GOMAXPROCS"
run_phase paired-build ../raw/paired-build.log go test -c -o ../tmp/paired .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/paired ../paired.sh)"
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 for shape in large dense-small;do
  for i in {0..8};do
   case $((i%3)) in 0) modes=(stock indices presized);; 1) modes=(indices presized stock);; 2) modes=(presized stock indices);; esac
   for mode in "${modes[@]}";do
    env MA2723_SHAPE="$shape" MA2723_MODE="$mode" MA2723_BLOCK="$i" ../tmp/paired -test.v -test.run "^TestMA2723TimedControlProcess$" -test.timeout=20s
   done
  done
 done
 '
printf '0\n' >../paired.exit
