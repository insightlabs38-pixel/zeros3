#!/usr/bin/env bash
set -euo pipefail
d=$1; cd "$d/ma60"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=3 TMPDIR="$d/ma60/tmp"
for m in enum-stock enum-check;do
 cp code/rep_enum_test.go "$m/ma60_rep_enum_test.go"
 rc=0
 (cd "$m"; MA60_REP_WIDE=1 go test -v -count=1 -timeout 8m -run '^TestMA60(RepresentationEnumeration|MigrationPriceGateUnchanged)$|^Test(AuthorityPlannerRepGroupsExact|DF3CompiledOptimizer)$') >"raw/rep-wide-$m.txt" 2>&1 || rc=$?
 grep -q 'MA60MIGRATION_PRICE offered=0' "raw/rep-wide-$m.txt"
 if [ "$m" = enum-stock ];then
   test "$rc" = 1
   test "$(grep -c 'modeled price suppressed valid native representation candidates' "raw/rep-wide-$m.txt")" = 4
 else
   test "$rc" = 0
 fi
done
(cd enum-check;go test -race -v -count=1 -timeout 8m -run '^TestMA60(RepresentationEnumeration|MigrationPriceGateUnchanged)$') >raw/rep-race.txt 2>&1
(cd enum-check;go build -trimpath -o ../tmp/zeros3-ma60-rep zeros3.go;sha256sum zeros3.go ../tmp/zeros3-ma60-rep) >raw/rep-standalone.sha256
