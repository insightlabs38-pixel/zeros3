#!/bin/bash
set -euo pipefail
repo=${1:?repo}
read -ra choices <raw/selected.txt
test -n "${choices[*]}"
cp code/alias_test.go full/ma58_alias_test.go
for m in stock selected outside;do
 case "$m" in
  stock) cp base/zeros3.go full/zeros3.go;;
  selected) python3 code/variants.py base/zeros3.go full/zeros3.go "${choices[@]}";;
  outside) python3 code/variants.py base/zeros3.go full/zeros3.go outside;;
 esac
 gofmt -w full/zeros3.go
 (cd full;go test -c -o "../tmp/aliases-$m.test")
done
if [ ! -s tmp/aliases-ready ];then
 MA58_ALIAS_SAVE="$PWD/tmp/aliases-fixture" tmp/aliases-stock.test -test.v -test.run '^TestMA58AliasPrepare$' -test.timeout 6m >raw/alias-prepare.txt 2>&1
 echo ready >tmp/aliases-ready
fi
for i in {1..5};do
 if ((i%2==0));then c=5;ms=(outside selected stock);else c=2;ms=(stock selected outside);fi
 for m in "${ms[@]}";do
  w=$(mktemp -d "$PWD/tmp/ma58-aliases.XXXXXXXX")
  cp -a tmp/aliases-fixture/. "$w/"
  MA58_ALIAS_STORE="$w" GOMAXPROCS=1 taskset -c "$c" "tmp/aliases-$m.test" -test.run '^$' -test.bench '^BenchmarkMA58Aliases$' -test.benchtime 500ms -test.benchmem >"raw/alias-$m-$i.txt"
  rm -rf -- "$w"
 done
done
python3 code/pairs.py alias >raw/alias-pairs.tsv
