#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?local read-only clone containing DF39}")
mode=${2:-Exact}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sed -n '100149,101762p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/source.sha256
export GOFLAGS=${GOFLAGS:--p=1} GOMAXPROCS=${GOMAXPROCS:-2}
export MA71_FIXTURES="$PWD/tmp/fixtures"
if [[ ! -f "$MA71_FIXTURES/gofmt-holdout.bin" ]]; then
 python3 ../MA69/code/fixtures.py "$MA71_FIXTURES" "$(dirname "$(command -v go)")/gofmt" >raw/fixtures.txt
fi
(cd "$MA71_FIXTURES"; sha256sum -c "$OLDPWD/raw/fixtures.sha256")
selected=bindguard-indexed-geometry-stitch-scratch-cells-pair
compile_deeper(){
 for v in "$@";do
  cp code/ma71_{guard_test,replay_test}.go "tmp/$v/"
  (cd "tmp/$v"; go test -c -o deeper.test zeros3.go ma71_test.go ma71_guard_test.go ma71_replay_test.go)
 done
}
case "$mode" in
Exact)
 bash code/build.sh stock "$selected" cells-cellwide
 compile_deeper stock "$selected"
 for v in stock "$selected";do
  "tmp/$v/deeper.test" -test.run '^TestMA71' -test.v >"raw/reproduced-exact-$v.txt"
 done
 diff -u <(grep -E 'artifacts|detached version' raw/reproduced-exact-stock.txt) <(grep -E 'artifacts|detached version' "raw/reproduced-exact-$selected.txt")
 "tmp/cells-cellwide/engine.test" -test.run '^TestMA71CellKey$' -test.v
 ;;
Bench)
 bash code/build.sh stock bindguard bindguard-indexed-geometry bindguard-indexed-geometry-stitch-scratch-tables positions-cells-pair cells-pair cells-cellwide "$selected"
 compile_deeper stock "$selected"
 for i in 1 2 3; do
  for v in stock bindguard bindguard-indexed-geometry bindguard-indexed-geometry-stitch-scratch-tables positions-cells-pair cells-pair cells-cellwide; do
   echo "variant=$v run=$i"
   env -u GOGC "tmp/$v/engine.test" -test.run '^$' -test.bench '^BenchmarkMA71(Native|Compiler|CellKey)' -test.benchtime 120ms
  done
  for v in stock "$selected"; do
   echo "variant=$v run=$i deeper"
   env -u GOGC "tmp/$v/deeper.test" -test.run '^$' -test.bench '^BenchmarkMA71(DetachedNative|GeometryOnly)$' -test.benchtime 120ms
  done
 done
 ;;
Race)
 bash code/build.sh "$selected"
 cp code/ma71_{guard_test,replay_test}.go "tmp/$selected/"
 (cd "tmp/$selected"; go test -race -run '^TestMA71(NativeRace|BindingFallback|FrameProof|BindingBudget)$' -v zeros3.go ma71_test.go ma71_guard_test.go ma71_replay_test.go)
 ;;
Root)
 mkdir -p tmp/root
 git -C "$repo" archive "$pin" | tar -x -C tmp/root --wildcards 'zeros3_*test.go' 'go.mod'
 python3 code/candidates.py base/zeros3.go tmp/root/zeros3.go "${selected//-/,}"
 gofmt -w tmp/root/zeros3.go
 (cd tmp/root; go test -run '^Test(GF7TranslatedControl|GF7TranslatedAuthority|DFSatReplayContextBeforeFetch|DFSatSignedScopeAndCorruption|DF8ExactTokenFactoring|GF2NativeAuthority)$' -v)
 go vet tmp/root/zeros3.go
 go build -o tmp/root/zeros3 tmp/root/zeros3.go
 ;;
*) exit 2 ;;
esac
