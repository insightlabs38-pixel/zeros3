#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")";pwd);cd "$here"
go=$1
export GOCACHE="$2" GOMAXPROCS=4
for a in stock migration; do
 dir="variants/migration-$a";mkdir -p "$dir"
 cp go.mod ma27_test.go ma27_review_test.go ma27_migration_test.go "$dir"
 cp zeros3.go "$dir/zeros3.go"
 if [[ $a = migration ]];then
  (cd "$dir"; git apply --check ../../patches/migration.patch;git apply ../../patches/migration.patch)
 fi
 (cd "$dir"; "$go" test -c -o "$here/$a.migrate" .) >"raw/$a.migrate-build.log" 2>&1
 ./"$a.migrate" -test.run='^TestMA27LegacyCopy$' -test.v >"raw/$a.migrate-exact.log"
done
for n in 1 2 3 4 5; do
 if ((n%2)); then order='stock migration'; else order='migration stock'; fi
 for a in $order; do
  "./$a.migrate" -test.run='^$' -test.bench='BenchmarkMA27Migration' -test.benchtime=4x -test.count=1 >"raw/migration-$n-$a.log" 2>&1
 done
done
