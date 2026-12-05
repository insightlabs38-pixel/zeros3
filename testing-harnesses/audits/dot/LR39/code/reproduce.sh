#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$2
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
ma60=715a3bf89ce170d8c30cb2ed65bc1f993149e932
mkdir -p tmp raw
export GOMAXPROCS=3 TMPDIR="$PWD/tmp"
case "$mode" in
model)
 go test -v code/{closure,closure_test,secondary,secondary_test}.go | tee raw/replay-model.txt
 ;;
bench)
 python3 code/variants.py code/closure.go tmp/variant
 for m in stock capacity packed packed-capacity; do
   cp code/closure_test.go "tmp/variant/$m/"
   (cd "tmp/variant/$m";gofmt -w closure.go;go test -v closure{,_test}.go;go test -c -o "../../closure-$m.test" closure{,_test}.go) >"raw/variant-test-$m.txt" 2>&1
 done
 for i in 1 2 3 4; do
   if ((i%2)); then order='stock capacity packed packed-capacity';cpu=${CPU_1:-2};else order='packed-capacity packed capacity stock';cpu=${CPU_2:-5};fi
   for m in $order; do
     GOMAXPROCS=1 taskset -c "$cpu" "tmp/closure-$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkLR39Closure$' -test.benchmem -test.benchtime=100ms >"raw/variant-$m-$i.txt"
   done
 done
 python3 code/summarize.py | tee raw/variant-summary.tsv
 ;;
native|race)
 mkdir -p base native
 git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
 sha256sum -c raw/source.sha256
 git -C "$repo" archive "$pin" zeros3.go go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '^zeros3.*_test.go$') | tar -xf - -C native
 for f in budget_test.go budget_quality_test.go; do
    git -C "$repo" show "$ma60:testing-harnesses/audits/dot/MA60/code/$f" >"native/lr39_ma60_$f"
 done
 python3 code/variants.py code/closure.go tmp/variant
 cp tmp/variant/packed-capacity/closure.go native/lr39_closure_test.go
 cp code/secondary.go native/lr39_secondary_test.go
 for f in native_test.go native_model_test.go full_optimizer_test.go; do cp "code/$f" "native/lr39_$f"; done
 if [[ "$mode" = race ]]; then
    go test -race -v code/{closure,closure_test,secondary,secondary_test}.go >raw/replay-model-race.txt
    (cd native;go test -race -v -timeout 8m -run '^TestLR39RescuesMA60$|^TestLR39Native$' .) >raw/replay-native-race.txt
 else
    (cd native; go test -c -o ../tmp/native.test)
    tmp/native.test -test.v -test.timeout 8m -test.run '^TestLR39FullOptimizer$|^TestLR39RescuesMA60$|^TestLR39Native$' >raw/replay-native-df32.txt
    if [[ -n "${LR39_TEXT_ROOT:-}" ]]; then
      for fam in text-wide ladder-wide; do
        LR39_FIXTURES="$LR39_TEXT_ROOT" LR39_FAMILY="$fam" tmp/native.test -test.v -test.run "^TestLR39Native$/^${fam}-" -test.timeout 8m >"raw/replay-native-$fam.txt"
        LR39_FIXTURES="$LR39_TEXT_ROOT" LR39_FAMILY="$fam" tmp/native.test -test.v -test.run '^TestLR39FullOptimizer$' -test.timeout 8m >"raw/replay-full-$fam.txt"
      done
    fi
    if [[ -n "${LR39_GROUP_ROOT:-}" ]]; then
      LR39_FIXTURES="$LR39_GROUP_ROOT" LR39_FAMILY=group-true tmp/native.test -test.v -test.run '^TestLR39Native$/^group-true-' -test.timeout 8m >raw/replay-native-group-true.txt
      LR39_FIXTURES="$LR39_GROUP_ROOT" LR39_FAMILY=group-true tmp/native.test -test.v -test.run '^TestLR39FullOptimizer$' -test.timeout 8m >raw/replay-full-group-true.txt
    fi
 fi
 ;;
*) printf 'unknown mode %s\n' "$mode" >&2; exit 2;;
esac
