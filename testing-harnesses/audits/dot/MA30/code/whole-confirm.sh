#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=1
root=$(pwd)
export MA30_TAR="${1:?LR19 native fixture}" MA30_FIXTURES="$root/native-fixtures" MA30_SQLITE="$root/field.db"
pin=()
cpu=$(awk '/^Cpus_allowed_list:/{split($2,a,/[-,]/);print a[1]}' /proc/self/status)
if [[ -n $cpu ]] && command -v taskset >/dev/null && taskset -c "$cpu" true;then pin=(taskset -c "$cpu");fi
printf 'GOMAXPROCS=1 cpu=%s\n' "${pin[*]:-native scheduler}" >raw/whole-host.txt
for i in 1 2 3 4 5;do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock borrow selective sqlite-only' || echo 'sqlite-only selective borrow stock');do
  match='^BenchmarkMA30Native$/^(SQLiteShape|SQLiteField|TAR)$/^WarmWhole$'
  [[ $v != sqlite-only ]] || match='^BenchmarkMA30Native$/^(SQLiteShape|SQLiteField)$/^WarmWhole$'
  "${pin[@]}" variants/$v.test -test.run '^$' -test.bench "$match" -test.benchtime=6x -test.benchmem -test.count=1 > "raw/whole-$v-$i.log"
 done
done
