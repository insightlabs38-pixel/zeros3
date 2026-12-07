#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma577";p="$d/ma573"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input"
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$p/native/." "$o/$k/"
 cp "$o/code/ma577_composed_coverage_linux_test.go" "$d/ma573/code/ma573_real_planner_linux_test.go" "$d/ma562/native/lr275_history_rank_test.go" "$o/$k/"
done
cd "$o/base";sha256sum -c "$p/raw/source.sha256"
cd "$o/native"
if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
 sha256sum -c "$p/raw/source.sha256"
 cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
 git apply --no-index --check "$o/code/ma577-lazy-coverage-on-compact-ranges.patch"
 git apply --no-index "$o/code/ma577-lazy-coverage-on-compact-ranges.patch"
 sha256sum -c "$o/raw/pinned-pregen.sha256"
 ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
 sha256sum zeros3.go >"$o/raw/source.sha256"
fi
for k in base native;do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  v="$k";test "$k" != alias || v=base
  cd "$o/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA577ComposedCoverage$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$d/ma558/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
for i in 0 1;do
 raw="$o/raw/planner-pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  v="$k";test "$k" != alias || v=base
  cd "$o/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/raw/$v.test" -test.run '^TestMA573RealPlannerControlled$/^region$' -test.v -test.count=1 >>"$raw/$k.log" 2>&1
 done
 python3 "$d/ma573/code/compare.py" "$raw" >"$raw/compare.tsv"
done
for i in 0 1;do for k in base native alias;do grep 'MA577 retained' "$o/raw/pin-$i/$k.bench.log" | sed -E 's/^.* MA577 /MA577 /';done;done >"$o/raw/retained.tsv"
python3 - "$o/raw/retained.tsv" <<'PY'
from collections import Counter
import sys
a=Counter(open(sys.argv[1]).read().splitlines())
assert len(a)==3 and set(a.values())=={12},a
PY
