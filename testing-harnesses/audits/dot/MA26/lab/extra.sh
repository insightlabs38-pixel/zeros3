#!/usr/bin/env bash
set -euo pipefail
go=$1
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off MA26_JOURNALS="$PWD/journals"
python3 oracle.py
for arm in stock digestwriter catalog right rightcap;do
 case "$arm" in
  catalog) flags=digestwriter,catalog;;
  *) flags=$arm;;
 esac
 d="extra-$arm"
 mkdir -p "$d"
 python3 variants.py base.go.txt "$d/zeros3.go" "$flags"
 cp oracle_test.go ma26_{test,http_test,live_test}.go "$d/"
 "$(dirname "$go")/gofmt" -w "$d"/*.go
 (cd "$d";GOMAXPROCS=4 "$go" test -c -o "../$d.test" zeros3.go ma26_test.go oracle_test.go ma26_http_test.go ma26_live_test.go) >"raw/$d.build.log" 2>&1
done
for r in 1 2 3 4 5;do
 if ((r%2));then desc='stock digestwriter catalog';j='stock right rightcap';else desc='catalog digestwriter stock';j='rightcap right stock';fi
 for a in $desc;do
   ./extra-"$a.test" -test.run '^$' -test.bench '^BenchmarkMA26(SignedCatalog|SnapshotRead)/(64|1024|8192|4096)' -test.benchmem -test.benchtime=50ms -test.timeout=3m >"raw/$a.$r.extra"
 done
 for a in $j;do
   ./extra-"$a.test" -test.run '^$' -test.bench '^BenchmarkMA26JournalInspect$' -test.benchmem -test.benchtime=60ms -test.timeout=3m >"raw/$a.$r.right"
 done
done
for a in stock digestwriter catalog right rightcap;do
 ./extra-"$a.test" -test.run '^TestMA26(SnapshotExact|SignedCatalog|JournalExact|LiveAppendReceipt)$' -test.v -test.timeout=3m >"raw/$a-extra.log"
done
