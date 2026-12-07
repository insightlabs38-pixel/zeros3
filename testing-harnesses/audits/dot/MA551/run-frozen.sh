#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma551"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA538_INPUTS="$d/ma541/input" MA551_FIXTURES="$o/frozen"
go="$d/toolchain/go/bin/go"
mkdir -p "$MA551_FIXTURES"
for k in base native;do
 cd "$o/$k"
 cp "$o/code/ma551_namespace_payload_cost_linux_test.go" .
 # Preserve source and bench logs; the replaced executable is rebuildable.
 sha256sum "$o/raw/$k.test" >>"$d/scratch-removed-comparator-binaries.sha256"
 rm -- "$o/raw/$k.test"
 "$go" test -c -o "$o/raw/$k.frozen.test" >"$o/raw/$k.frozen.compile.log" 2>&1
done
(cd "$o/raw";sha256sum *.frozen.test)> "$o/raw/frozen-binaries.sha256"
cd "$o/base";MA551_POPULATE=1 GOMAXPROCS=1 "$o/raw/base.frozen.test" -test.run '^TestMA551NamespacePayloadCost$' -test.v -test.count=1 >"$o/raw/populate.log" 2>&1
(cd "$MA551_FIXTURES";find . -type f -print0|LC_ALL=C sort -z|xargs -0 sha256sum | sha256sum)> "$o/raw/fixture-before.sha256"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/frozen-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1; then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
   v="$k";test "$v" != alias || v=base
   cd "$o/$v"
   GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.frozen.test" -test.run '^TestMA551NamespacePayloadCost$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$o/code/summarize_frozen.py" "$raw" >"$raw/summary.tsv"
done
(cd "$MA551_FIXTURES";find . -type f -print0|LC_ALL=C sort -z|xargs -0 sha256sum | sha256sum)> "$o/raw/fixture-after.sha256"
cmp "$o/raw/fixture-before.sha256" "$o/raw/fixture-after.sha256"
