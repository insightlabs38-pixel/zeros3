#!/usr/bin/env bash
set -euo pipefail
d=$(realpath "$1");stock=/tmp/zs-base211/zeros3.go;final=/tmp/zs-resume/studies/1868/final/zeros3.go
[[ $(git hash-object "$stock") = 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9 ]]
[[ $(git hash-object "$final") = 52f0281923b30266a81b48c5ddccb0bbb8d94628 ]]
tmp=$(mktemp -d /tmp/zeros3-brotli-cpu.XXXXXX);trap 'rm -rf "$tmp"' EXIT
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOTMPDIR="$tmp"
mkdir -p "$d/out" "$tmp/s"
for arm in stock final;do
 if [[ $arm = stock ]];then src=$stock;else src=$final;fi
 cp "$src" "$tmp/s/zeros3.go";cp "$d/bench_test.go" "$tmp/s/"
 cp /tmp/zs-resume/owner_helpers1467_test.go "$tmp/s/owner_helpers_test.go"
 (cd "$tmp/s";go test -c -o "$tmp/$arm" *.go) > "$d/out/build-$arm.txt" 2>&1
 git hash-object "$src" > "$d/out/engine-$arm.txt"
done
sha256sum "$tmp/stock" "$tmp/final" "$d/bench_test.go" > "$d/out/input-binary.sha256"
for pair in $(seq 0 7);do
 if (( pair%2 ));then arms=(final stock);else arms=(stock final);fi
 for arm in "${arms[@]}";do
  env GOMAXPROCS=1 GOGC=90 "$tmp/$arm" -test.run '^TestBacklogBrotliCPU1890$' -test.v -test.timeout=3m > "$d/out/$pair-$arm.txt" 2>&1
 done
done
echo 0 > "$d/out/qualification.exit"
