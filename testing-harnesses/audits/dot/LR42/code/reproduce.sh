#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?path to a checkout containing DF39}")
mode=${2:-analyze}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp/{stock,native,stored,coalesce}
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
echo '4c796ba796b25b23ec94b718ef19056a8059a193cf4720fa11c8abc0c813737d  base/zeros3.go' | sha256sum -c
python3 code/fixtures.py tmp/cases base/zeros3.go
export LR42_CASES="$PWD/tmp/cases"
export GOFLAGS=${GOFLAGS:--p=1}
export GOMAXPROCS=${GOMAXPROCS:-2}
cpu=()
if [[ -n "${LR42_CPUS:-}" ]]; then cpu=(taskset -c "$LR42_CPUS"); fi
cp base/zeros3.go tmp/stock/
python3 code/native_variant.py base/zeros3.go tmp/native/zeros3.go
python3 code/stored_variant.py base/zeros3.go tmp/stored/zeros3.go
python3 code/coalesce_variant.py tmp/native/zeros3.go tmp/coalesce/zeros3.go
gofmt -w tmp/{stock,native,stored,coalesce}/zeros3.go
build(){
  local k=$1; shift
  cp code/lr42_*test.go "tmp/$k/"
  ( cd "tmp/$k"; "${cpu[@]}" go test "$@" -c -o "../$k.test" )
}
run(){ local k=$1; shift; "${cpu[@]}" "tmp/$k.test" -test.v -test.timeout=16m "$@"; }
case "$mode" in
 analyze)
  build stock zeros3.go lr42_range_test.go lr42_native_test.go lr42_adaptive_test.go
  run stock -test.run '^TestLR42ExactRanges$' >raw/exact.txt
  run stock -test.run '^TestLR42AdaptiveHeaders$' >raw/adaptive.txt
  python3 code/summarize.py raw/exact.txt assert
  python3 code/summarize.py raw/exact.txt exact >raw/exact-summary.csv
  python3 code/summarize.py raw/exact.txt shapes >raw/cases-summary.csv
  python3 code/policies.py raw adaptive >raw/adaptive-summary.csv
  ;;
 native)
  build native zeros3.go lr42_range_test.go lr42_native_test.go lr42_index_proof_test.go
  LR42_TAGGED=1 run native -test.run '^TestLR42(NativeZIP|IndexedWholeProof)$' >raw/native-all.txt
  python3 code/summarize.py raw/native-all.txt native >raw/native-summary.csv
  build stored zeros3.go lr42_range_test.go lr42_native_test.go lr42_stored_edges_test.go
  LR42_NATIVE_CASE=raw-deflate-stored LR42_NATIVE_MODE=legacy run stored -test.run '^TestLR42(StoredBlockEdges|NativeZIP)$' >raw/stored-edges.txt
  for i in 1 2 3 4 5; do
   variants=(native stored); [[ $((i%2)) == 1 ]] || variants=(stored native)
   for v in "${variants[@]}"; do
    LR42_NATIVE_CASE=raw-deflate-stored LR42_NATIVE_MODE=legacy run "$v" -test.run '^TestLR42NativeZIP$' >"raw/paired-stored-$i-$v.txt"
   done
  done
  python3 code/policies.py raw stored >raw/stored-summary.csv
  ;;
 shaped)
  build coalesce zeros3.go lr42_range_test.go lr42_native_test.go lr42_index_proof_test.go
  for f in json-default zeros3-go-holdout mixed-zip; do
   for m in explicit explicit-ahead explicit-coalesce; do
    LR42_NATIVE_CASE="$f" LR42_NATIVE_MODE="$m" LR42_TAGGED=1 run coalesce -test.run '^TestLR42NativeZIP$' >"raw/coalesce-$f-$m.txt"
   done
  done
  python3 code/policies.py raw coalesce >raw/coalesce-summary.csv
  for delay in 1500 5000; do
   for m in legacy explicit explicit-ahead explicit-coalesce; do
    LR42_DELAY_US="$delay" LR42_BANDWIDTH_MIB=100 LR42_NATIVE_CASE=json-default LR42_NATIVE_MODE="$m" LR42_TAGGED=1 run coalesce -test.run '^TestLR42NativeZIP$' >"raw/shaped-$delay-$m.txt"
   done
  done
  ;;
 qualify)
  mkdir -p tmp/root-qual
  git -C "$repo" archive "$pin" | tar -x -C tmp/root-qual --wildcards 'zeros3_*test.go' 'go.mod'
  cp tmp/native/zeros3.go tmp/root-qual/
  (cd tmp/root-qual; "${cpu[@]}" go test -c -o ../root-qual.test)
  for profile in legacy explicit; do
   ZEROS3_ZIP_SEEK_LAB="$profile" run root-qual -test.run '^Test(B8(CanonicalCrossFormat|ZipExact|ConcurrentReads)|DF30CanonCache)$' >"raw/root-$profile.txt"
  done
  for engine in native stored; do
   go vet "tmp/$engine/zeros3.go"
   go build -o "tmp/$engine-app" "tmp/$engine/zeros3.go"
  done
  ;;
 race)
  build stored -race zeros3.go lr42_range_test.go lr42_native_test.go lr42_stored_edges_test.go
  LR42_NATIVE_CASE=raw-deflate-stored LR42_NATIVE_MODE=legacy run stored -test.run '^TestLR42(StoredBlockEdges|NativeZIP)$' >raw/stored-race.txt
  build native -race zeros3.go lr42_range_test.go lr42_native_test.go lr42_index_proof_test.go
  LR42_NATIVE_CASE=json-default LR42_NATIVE_MODE=explicit LR42_TAGGED=1 run native -test.run '^TestLR42(IndexedWholeProof|NativeZIP)$' >raw/native-race.txt
  ;;
 *) echo "unknown gate: $mode" >&2; exit 2 ;;
esac
