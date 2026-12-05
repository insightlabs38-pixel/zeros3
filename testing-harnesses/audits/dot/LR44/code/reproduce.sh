#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(realpath "${1:?read-only checkout containing DF39}")
mode=${2:-Exact}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base raw tmp/lab
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sha256sum -c raw/source.sha256
export GOFLAGS=${GOFLAGS:--p=1} GOMAXPROCS=${GOMAXPROCS:-2}
export MA71_FIXTURES="$PWD/tmp/fixtures"
if [[ ! -f "$MA71_FIXTURES/gofmt-holdout.bin" ]]; then
  python3 ../MA69/code/fixtures.py "$MA71_FIXTURES" "$(dirname "$(command -v go)")/gofmt" >raw/fixtures.txt
fi
(cd "$MA71_FIXTURES"; sha256sum -c "$OLDPWD/raw/fixtures.sha256")
python3 code/factor_validation.py base/zeros3.go tmp/lab/zeros3.go
cp code/*_test.go tmp/lab/
case "$mode" in
Exact)
 (cd tmp/lab; go test -v -run '^TestLR44' zeros3.go *_test.go)
 ;;
Bench)
 (cd tmp/lab; env -u GOGC go test -run '^$' -bench '^BenchmarkLR44' -benchtime 100ms -count 3 zeros3.go *_test.go)
 ;;
Bounds)
 (cd tmp/lab; go test -v -run '^TestLR44(RecipeBounds|PageProof)$' -fuzz '^FuzzLR44PackedBounds$' -fuzztime 15s zeros3.go *_test.go)
 ;;
*) exit 2 ;;
esac
