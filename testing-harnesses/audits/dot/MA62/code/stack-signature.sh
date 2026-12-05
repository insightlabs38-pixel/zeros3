#!/usr/bin/env bash
set -euo pipefail
for i in 1 2 3 4;do
 if ((i%2));then a='stock scope-lazy scope-oracle';z='stock signature signature-gated';c=${CPU_1:-2};
 else a='scope-oracle scope-lazy stock';z='signature-gated signature stock';c=${CPU_2:-5};fi
 for m in $a;do
   GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA62Scope/global/(2048|8192)$' -test.benchmem -test.benchtime=1x >"raw/stack-$m-$i.txt"
 done
 for m in $z;do
   GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.cpu 1 -test.run '^$' -test.bench '^BenchmarkMA62SettledSignature$' -test.benchmem -test.benchtime=85ms >"raw/siggated-$m-$i.txt"
 done
done
python3 code/receipts.py stack >raw/stack-pairs.tsv
python3 code/receipts.py signature-gated >raw/signature-gated-pairs.tsv
