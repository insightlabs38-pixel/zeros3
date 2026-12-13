#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f lr810/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2729/src";owner="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr810/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" lr810/src/;done
cp "$owner" lr810/src/zeros3.go
gofmt -w lr810/namespace_sync_test.go
cp lr810/namespace_sync_test.go lr810/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr810/src/{zeros3.go,namespace_sync_test.go,zeros3_b4_test.go,zeros3_df72_test.go});$GOMAXPROCS"
cd lr810/src
run_phase build ../raw/build.log go test -c -o ../tmp/runner .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/runner ../run.sh)"
run_phase stopped ../raw/stopped.log ../tmp/runner -test.v -test.run '^TestLR810AbortedGroupLeavesOriginals$' -test.timeout=60s
run_phase paired ../raw/paired.log bash -c '
 set -euo pipefail
 for t in 1 3;do
  for pair in {0..5};do
   case "$pair" in
      0) sizes=(1 8 96);;
      1) sizes=(8 96 1);;
      2) sizes=(96 1 8);;
      3) sizes=(96 8 1);;
      4) sizes=(8 1 96);;
      5) sizes=(1 96 8);;
   esac
   for size in "${sizes[@]}";do
    env LR810_GROUP="$size" LR810_TIERS="$t" LR810_PAIR="$pair" ../tmp/runner -test.v -test.run "^TestLR810NamespaceBarrierBatch$" -test.timeout=110s
   done
  done
 done
 '
printf '0\n' >../run.exit
