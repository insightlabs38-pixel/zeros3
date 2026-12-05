#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$(realpath "$2") here=$PWD
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp
export TMPDIR="$here/tmp" GOMAXPROCS=${GOMAXPROCS:-2}
if [[ -n ${MA65_FIXTURES:-} ]];then export MA65_FIXTURES=$(realpath "$MA65_FIXTURES");fi
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sed -n '94849,95447p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/scope.sha256
cpu=${CPU_1:-2} other=${CPU_2:-5}
unit() {
 local v=$1 files=$2 d="tmp/repro-unit-$1"
 mkdir -p "$d"; cp base/zeros3.go "$d/"
 (cd "$d";git apply --check "$here/patches/$v.patch";git apply "$here/patches/$v.patch")
 cp "code/$files" "$d/"
 (cd "$d";go test -p=2 -c -o "../repro-unit-$v.test" zeros3.go "$files")
}
root_test() {
 local v=$1 d="tmp/repro-root-$1"
 mkdir -p "$d";cp base/zeros3.go "$d/"
 if [[ $v != stock && $v != index ]];then (cd "$d";git apply --check "$here/patches/$v.patch";git apply "$here/patches/$v.patch");fi
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin" | grep '^zeros3.*_test.go$') | tar -xf - -C "$d"
 cp code/native_test.go "$d/ma65_native_test.go"
 python3 code/instrument.py "$d/zeros3.go"
 if [[ $v == index ]];then
  cp code/index_trace_test.go "$d/ma65_index_trace_test.go"
  python3 code/index_trace.py "$d/zeros3.go"
  python3 - "$d/ma65_native_test.go" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1])
s=p.read_text().replace("func ma65NativeObs()", "var ma65TraceObserver func(byte,*rgEval,[]int32)\n\nfunc ma65NativeObs()",1)
p.write_text(s.replace("switch event {","if ma65TraceObserver!=nil {ma65TraceObserver(event,e,ids)}\n switch event {",1))
PY
  gofmt -w "$d/ma65_native_test.go"
 fi
 gofmt -w "$d/zeros3.go"
 (cd "$d";go test -p=2 -c -o "../repro-root-$v.test" .)
}
native_run() {
 local variant=$1 family=$2 out=$3
 MA65_FAMILY="$family" taskset -c "$cpu,$other" "tmp/repro-root-$variant.test" -test.run '^TestMA65NativePublication$' -test.v -test.timeout 8m >"$out"
}
case "$mode" in
kernels)
 unit selected kernels_test.go
 unit meta metadata_test.go
 for v in selected meta;do "tmp/repro-unit-$v.test" -test.run '^TestMA65' -test.v >"raw/repro-unit-$v.txt";done
 for i in 1 2 3 4 5;do
  if ((i%2));then first="$cpu";s='scan index';m='marshal size';else first="$other";s='index scan';m='size marshal';fi
  for x in $s;do GOMAXPROCS=1 taskset -c "$first" tmp/repro-unit-selected.test -test.cpu=1 -test.run '^$' -test.bench "^BenchmarkMA65Statuses$/^.*$/^$x$" -test.benchmem -test.benchtime=110ms >"raw/bench-status-$x-$i.txt";done
  for x in $m;do GOMAXPROCS=1 taskset -c "$first" tmp/repro-unit-meta.test -test.cpu=1 -test.run '^$' -test.bench "^BenchmarkMA65DeltaMetadata$/^.*$/^$x$" -test.benchmem -test.benchtime=120ms >"raw/bench-meta-$x-$i.txt";done
 done
 python3 code/summarize.py status >raw/status.tsv
 python3 code/summarize.py metakernel >raw/meta-kernel.tsv
 ;;
native)
 : "${MA65_FIXTURES:?fresh LR37 fixture parent required}"
 for v in stock sources selected hybrid meta;do root_test "$v";done
 for p in 1 2;do for f in df32 text-wide ladder-wide binary-wide;do GOMAXPROCS=$p native_run stock "$f" "raw/baseline-$f-$p.txt";done;done
 python3 code/summarize.py baseline >raw/baseline.tsv
 for i in 1 2 3;do
  case $i in 1) order='stock sources selected';;2) order='selected stock sources';;*) order='sources selected stock';;esac
  for f in df32 text-wide ladder-wide;do
   for v in $order;do MA65_REQUIRE_PR=1 native_run "$v" "$f" "raw/main-$f-$v-$i.txt";done
   for p in selected sources;do for v in stock "$p";do cp "raw/main-$f-$v-$i.txt" "raw/cmp-$p-$f-2-$v-$i.txt";done;done
  done
  if ((i%2));then s='stock hybrid';c='stock meta';else s='hybrid stock';c='meta stock';fi
  for f in text-wide ladder-wide;do for v in $s;do MA65_RETAIN_CONTROL=1 native_run "$v" "$f" "raw/hybrid-$f-$v-$i.txt";done;done
  for f in df32 text-wide;do for v in $c;do native_run "$v" "$f" "raw/cold-$f-$v-$i.txt";done;done
 done
 for i in 1 2 3 4 5;do
  if ((i%2));then order='stock sources';else order='sources stock';fi
  for v in $order;do native_run "$v" fanout "raw/cmp-sources-fanout-2-$v-$i.txt";done
 done
 for p in selected sources;do python3 code/summarize.py native "$p" 3 df32:2 text-wide:2 ladder-wide:2 >"raw/$p-pairs.tsv";done
 python3 code/summarize.py native sources 5 fanout:2 >raw/fanout-pairs.tsv
 for p in cold hybrid;do python3 code/summarize.py "$p" >"raw/$p-pairs.tsv";done
 ;;
trace)
 : "${MA65_FIXTURES:?fresh LR37 fixture parent required}"
 root_test stock
 root_test index
 for f in text-wide ladder-wide fanout;do
  MA65_PROFILE=1 MA65_DECK="$here/raw/deck-$f.txt" MA65_FAMILY=$f taskset -c "$cpu,$other" "$here/tmp/repro-root-stock.test" -test.v -test.run '^TestMA65NativePublication$' -test.cpuprofile "$here/tmp/repro-apply-$f.pprof" -test.timeout 8m >"raw/trace-stock-$f.txt"
  go tool pprof -top -cum -relative_percentages -nodecount 35 -tagfocus 'phase:apply' tmp/repro-root-stock.test "tmp/repro-apply-$f.pprof" >"raw/profile-apply-cum-$f.txt"
 done
 for f in df32 text-wide ladder-wide fanout;do
  MA65_INDEX_OUT="$here/raw/index-$f.txt" MA65_FAMILY=$f taskset -c "$cpu,$other" tmp/repro-root-index.test -test.v -test.run '^TestMA65IndexTrace$' -test.timeout 8m >"raw/index-native-$f.txt"
 done
 python3 code/index_replay.py raw/index-{df32,text-wide,ladder-wide,fanout}.txt >raw/index-replay.tsv
 python3 code/deck.py raw/deck-*.txt >raw/deck-analysis.tsv
 ;;
qualify)
 unit selected kernels_test.go
 unit meta metadata_test.go
 for v in selected meta;do
  f=kernels_test.go;if [[ $v == meta ]];then f=metadata_test.go;fi
  d="tmp/repro-unit-$v"
  (cd "$d";go vet zeros3.go "$f";go test -p=2 -race -count=1 -v -run '^TestMA65' zeros3.go "$f";go build -p=2 -trimpath -o "../repro-standalone-$v" zeros3.go)
 done
 for v in selected hybrid;do
  root_test "$v"
  (cd "tmp/repro-root-$v";go vet .;go test -race -p=2 -v -count=1 -timeout 8m -run '^Test(DF32ParallelApplyExact|DF32ParallelCancel|B6BridgedTransition|B7LazyRepCandidates|MA65ReportPartial)$' .)
 done
 ;;
*)exit 2;;
esac
