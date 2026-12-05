#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$2 p="$PWD"
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base tmp raw
export TMPDIR="$PWD/tmp" GOMAXPROCS=3
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sha256sum -c raw/source.sha256
export LR40_CAPTURE="$PWD/tmp/native-captures"
small(){
 go test -c -o tmp/pack.test code/{pack,pack_test,clean,clean_test}.go
}
root(){
 local type=$1 d="tmp/native-$1"
 mkdir -p "$d"
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '^zeros3.*_test.go$') | tar -xf - -C "$d"
 cp base/zeros3.go "$d/"
 (cd "$d";git apply --check "$p/patches/$type-instrumentation.patch";git apply "$p/patches/$type-instrumentation.patch")
 if [[ "$type" = bridge ]];then
   cp code/bridge_test.go "$d/lr40_bridge_test.go"
   cp code/pack.go "$d/lr40_pack_test.go"
 else
   cp code/native_test.go "$d/lr40_native_test.go"
 fi
 (cd "$d"; go test -c -o "../$type.test")
}
case "$mode" in
smoke)
 small
 tmp/pack.test -test.v -test.run '^TestLR40(PackGuard|MaskBound)$'
 ;;
capture)
 root capture
 for f in df32 text-wide ladder-wide group-true;do
  path="${LR40_TEXT_ROOT:-}";if [[ "$f" = group-true ]];then path="${LR40_GROUP_ROOT:-}";fi
  LR40_FAMILY="$f" LR40_FIXTURES="$path" LR40_OUTPUT="$LR40_CAPTURE" GOMAXPROCS=1 taskset -c "${CPU_1:-2}" tmp/capture.test -test.v -test.timeout 7m -test.run '^TestLR40Capture$' >"raw/native-$f.txt"
 done
 python3 code/inventory.py "$LR40_CAPTURE" >raw/inventory.tsv
 ;;
packs)
 small
 tmp/pack.test -test.v -test.timeout 8m -test.run '^TestLR40(PackGuard|MaskBound|NativeGeometry|CleanNative)$' >raw/verified-packs.txt
 python3 code/replay.py "$LR40_CAPTURE" >raw/retention-replay.tsv 2>raw/replay-proof.txt
 python3 code/summarize.py geometry >raw/geometry-pairs.tsv
 python3 code/summarize.py clean >raw/clean-pairs.tsv
 ;;
timing)
 small
 for i in 1 2 3 4;do
  if ((i%2));then order='loose pack-open pack-sorted pack-hash';c=${CPU_1:-2};else order='pack-hash pack-sorted pack-open loose';c=${CPU_2:-5};fi
  for v in $order;do
   LR40_BENCH_MODE="$v" GOMAXPROCS=1 taskset -c "$c" tmp/pack.test -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkLR40ExactLookups$' -test.benchmem -test.benchtime=115ms >"raw/trace-lookup-$v-$i.txt"
  done
 done
 GOMAXPROCS=1 taskset -c "${CPU_1:-2}" tmp/pack.test -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkLR40Reopen$' -test.benchmem -test.benchtime=125ms -test.count 3 >raw/reopen-bench.txt
 python3 code/summarize.py lookup >raw/lookup-pairs.tsv
 ;;
bridge)
 root bridge
 for i in 1 2 3;do
  if ((i%2));then reverse=0;c=${CPU_1:-2};else reverse=1;c=${CPU_2:-5};fi
  for f in df32 text-wide ladder-wide;do
   LR40_FAMILY="$f" LR40_FIXTURES="${LR40_TEXT_ROOT:-}" LR40_REVERSE="$reverse" GOMAXPROCS=1 taskset -c "$c" tmp/bridge.test -test.v -test.timeout 7m -test.run '^TestLR40NativeBridge$' >"raw/bridge-$f-$i.txt"
  done
 done
 python3 code/summarize.py bridge >raw/bridge-pairs.tsv
 ;;
qualify)
 go vet code/{pack,pack_test,clean,clean_test}.go
 go test -race -v -run '^TestLR40(PackGuard|MaskBound|NativeGeometry|CleanNative)$' code/{pack,pack_test,clean,clean_test}.go
 root bridge
 (cd tmp/native-bridge; LR40_FAMILY=df32 go test -race -v -timeout 8m -run '^TestLR40NativeBridge$')
 ;;
*) echo "unknown mode $mode" >&2;exit 2;;
esac
