#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?local read-only clone with DF39}")
mode=${2:-Exact}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp/fixtures
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sed -n '101763,103052p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/source.sha256
export MA72_FIXTURES="$PWD/tmp/fixtures"
export GOFLAGS=${GOFLAGS:--p=1} GOMAXPROCS=${GOMAXPROCS:-2}
for f in testdata/p7/pa_lz4_raw.parquet testdata/p7/rocksdb_lz4_small.sst testing-harnesses/z3/parquetz3/testdata/pa_snappy_v1.parquet testing-harnesses/z3/parquetz3/testdata/pa_zstd_v1.parquet; do
 git -C "$repo" show "$pin:$f" >"tmp/fixtures/$(basename "$f")"
done
(cd tmp/fixtures; sha256sum -c "$OLDPWD/raw/fixtures.sha256")
selected=table-segments-hard-scratch-clip-build-source-guard-short
makeProbe(){
 for v in "$@"; do
  mkdir -p "tmp/$v"
  python3 code/candidates.py base/zeros3.go "tmp/$v/zeros3.go" "${v//-/,}"
  gofmt -w "tmp/$v/zeros3.go"
  cp code/ma72_{test,extra_test}.go "tmp/$v/"
  (cd "tmp/$v"; go test -c -o probe.test zeros3.go ma72_test.go ma72_extra_test.go)
 done
}
case "$mode" in
Exact)
 makeProbe stock "$selected"
 for v in stock "$selected";do
  "tmp/$v/probe.test" -test.run '^TestMA72Boundary$' -test.v >"raw/native-$v.txt"
 done
 diff -u <(grep '"type":"scope"' raw/native-stock.txt | sed -E 's/^[^{]*//') <(grep '"type":"scope"' "raw/native-$selected.txt" | sed -E 's/^[^{]*//')
 "tmp/$selected/probe.test" -test.run '^TestMA72(SpeculativeEnd|ShortWriter|RangeBounds|WindowRace)$' -test.v
 bash code/slide_probe.sh
 ;;
Bench)
 makeProbe stock clip table segments scratch crop source scratch-clip-build "$selected"
 for i in 1 2 3;do for v in stock clip table segments scratch crop source scratch-clip-build "$selected";do
  echo "variant=$v run=$i"
  env -u GOGC "tmp/$v/probe.test" -test.run '^$' -test.bench '^BenchmarkMA72' -test.benchtime 110ms
 done;done
 ;;
Race)
 makeProbe "$selected"
 (cd "tmp/$selected"; go test -race -v -run '^TestMA72(WindowRace|SpeculativeEnd|ShortWriter|RangeBounds)$' zeros3.go ma72_test.go ma72_extra_test.go)
 ;;
Root)
 mkdir -p tmp/root
 git -C "$repo" archive "$pin" | tar -x -C tmp/root --wildcards 'zeros3_*test.go' 'go.mod'
 python3 code/candidates.py base/zeros3.go tmp/root/zeros3.go "${selected//-/,}"
 gofmt -w tmp/root/zeros3.go
 cp code/ma72_{test,extra_test}.go tmp/root/
 abs="$PWD/tmp/root.test"
 (cd tmp/root; go test -c -o "$abs")
 (cd "$repo"; "$abs" -test.v -test.timeout 8m -test.run '^Test(B10Splice(Exact|Optimize|Damage|Refusals|SharedChild|ConcurrentReads|WindowCache|CrashMatrix)|B10SSTKindRanges|MA72(SpeculativeEnd|BodyWindowEdges|ShortWriter|RangeBounds))$')
 go vet tmp/root/zeros3.go
 go build -o tmp/root/zeros3 tmp/root/zeros3.go
 ;;
*) exit 2 ;;
esac
