#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$(realpath "$2") here=$PWD
df=a87a40f288f58495b4ec8049522ff31cd2fb4d43
ma=1cd36d953dd5e957e9a271b3993517b33b2747dd
mkdir -p base tmp raw
export GOMAXPROCS=2 TMPDIR="$here/tmp"
if [[ -n ${MA65_FIXTURES:-} ]];then export MA65_FIXTURES=$(realpath "$MA65_FIXTURES");fi
git -C "$repo" show "$df:zeros3.go" >base/zeros3.go
for f in index-df32 index-text-wide index-ladder-wide index-fanout deck-text-wide deck-ladder-wide deck-fanout;do
 if [[ ! -s raw/$f.txt ]];then git -C "$repo" show "$ma:testing-harnesses/audits/dot/MA65/raw/$f.txt" >"raw/$f.txt";fi
done
sha256sum -c raw/input.sha256
cpu=${CPU_SET:-2,5}
prepare(){
 for v in "$@";do
  local d="tmp/variants/$v";mkdir -p "$d";cp base/zeros3.go "$d/"
  if [[ $v != stock ]];then (cd "$d";git apply --check "$here/patches/$v.patch";git apply "$here/patches/$v.patch");fi
 done
 bash code/build_native.sh "$repo" "$@"
}
run(){
 local v=$1 f=$2 out=$3
 MA65_FAMILY=$f taskset -c "$cpu" "tmp/native-$v.test" -test.run '^TestLR41NativeIndex$' -test.v -test.timeout 8m >"$out"
}
case "$mode" in
analysis)
 python3 code/replay.py --controls 520 >raw/exact-controls.txt
 python3 code/replay.py raw/index-{df32,text-wide,ladder-wide,fanout}.txt >raw/policies.tsv
 python3 code/drift.py raw/index-{df32,text-wide,ladder-wide,fanout}.txt >raw/drift.tsv
 python3 code/stress.py >raw/stress.tsv
 ;;
trace)
 : "${MA65_FIXTURES:?fresh LR37 fixture parent required}"
 prepare stock dead future guarded
 for f in df32 text-wide ladder-wide binary-wide fanout;do
  LR41_DATA="$here/raw/capture-$f" run stock "$f" "raw/calibrate-$f.txt"
  run guarded "$f" "raw/native-guarded-$f.txt"
  if [[ $f != df32 ]];then
   for v in dead future;do LR41_DATA="$here/raw/capture-$v-$f" run "$v" "$f" "raw/calibrate-$v-$f.txt";done
  fi
  if [[ $f == *-wide ]];then
   LR41_CONTROL_MIB=96 LR41_DATA="$here/raw/capture-more-$f" run stock "$f" "raw/budget-$f.txt"
  fi
 done
 python3 code/native_summary.py calibration >raw/native-calibration.tsv
 python3 code/cpu_summary.py bounds >raw/native-budget.tsv
 python3 code/calibrate.py fit >raw/cost-fit.tsv
 python3 code/calibrate.py policy >raw/cost-policy.tsv
 ;;
timed)
 : "${MA65_FIXTURES:?fresh LR37 fixture parent required}"
 prepare stock dead future
 for i in 1 2 3;do
  case $i in 1) order='stock dead future';;2) order='future stock dead';;*) order='dead future stock';;esac
  for f in text-wide ladder-wide binary-wide;do for v in $order;do run "$v" "$f" "raw/pair-$f-$v-$i.txt";done;done
 done
 for f in df32 fanout;do for v in stock future;do GOMAXPROCS=1 run "$v" "$f" "raw/serial-$f-$v.txt";done;done
 python3 code/native_summary.py native >raw/native-pairs.tsv
 for i in 1 2 3 4 5;do
  if ((i%2));then runs='stock future';else runs='future stock';fi
  for f in text-wide ladder-wide binary-wide;do for v in $runs;do run "$v" "$f" "raw/cpu-$f-$v-$i.txt";done;done
 done
 python3 code/cpu_summary.py cpu >raw/native-cpu.tsv
 ;;
union)
 : "${MA65_FIXTURES:?fresh LR37 fixture parent required}"
 prepare stock
 cp code/union_test.go tmp/root-stock/lr41_union_test.go
 (cd tmp/root-stock;go test -p=2 -c -o ../native-union.test .)
 for f in df32 text-wide ladder-wide binary-wide fanout;do
  LR41_UNION_OUT="$here/raw/union-$f.tsv" MA65_FAMILY=$f taskset -c "$cpu" tmp/native-union.test -test.v -test.run '^TestLR41UnionShape$' -test.timeout 8m >"raw/union-proof-$f.txt"
 done
 python3 code/union_report.py >raw/union-summary.tsv
 ;;
qualify)
 prepare future guarded
 for v in future guarded;do
  cp code/advice_test.go "tmp/variants/$v/"
  (cd "tmp/variants/$v";go vet zeros3.go advice_test.go;go test -p=2 -race -v -run '^TestLR41' zeros3.go advice_test.go;go build -p=2 -trimpath -o "../standalone-$v" zeros3.go)
 done
 (cd tmp/root-future;go vet .;go test -p=2 -race -v -timeout 10m -run '^Test(DF32ParallelApplyExact|DF32ParallelCancel|B6BridgedTransition|MA65ReportPartial)$' .)
 if [[ -n ${MA65_FIXTURES:-} ]];then
  (cd tmp/root-future;MA65_FAMILY=binary-wide go test -p=2 -race -v -timeout 12m -run '^TestLR41NativeIndex$' .)
 fi
 ;;
*) exit 2;;
esac
