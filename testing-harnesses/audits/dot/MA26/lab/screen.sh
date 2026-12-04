#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off MA26_JOURNALS="$PWD/journals"
mkdir -p raw
if [[ ! -f raw/journal-fixtures.log ]] || ! grep -qx PASS raw/journal-fixtures.log;then
  ./stock.test -test.v -test.run '^TestMA26PersistJournals$' -test.timeout=3m >raw/journal-fixtures.log
fi
for r in 1 2 3 4 5;do
  if ((r%2));then
    snap='stock all digest stat bounds'; journal='stock all scanbuf scanonce'
  else
    snap='bounds stat digest all stock'; journal='scanonce scanbuf all stock'
  fi
  for a in $snap;do
    ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA26(SnapshotRead|Catalog)$' -test.benchmem -test.benchtime=40ms -test.timeout=4m >"raw/$a.$r.snap"
  done
  for a in $journal;do
    ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA26JournalInspect$' -test.benchmem -test.benchtime=60ms -test.timeout=3m >"raw/$a.$r.journal"
  done
done
for a in stock all digest stat bounds scanbuf scanonce;do
 ./"$a.test" -test.run '^TestMA26(SnapshotExact|JournalExact)$' -test.v -test.timeout=3m >"raw/$a-exact.log"
done
