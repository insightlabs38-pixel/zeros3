#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma572";p="$d/ma564"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR275_INPUT="$d/lr254/input"
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$p/native/." "$o/$k/"
 cp "$o/code/ma572_native_posting_ranges_linux_test.go" "$d/ma562/code/ma562_real_optimizer_linux_test.go" "$d/ma562/native/lr275_history_rank_test.go" "$o/$k/"
done
cd "$o/base";sha256sum -c "$p/raw/source.sha256"
cd "$o/native"
if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
 sha256sum -c "$p/raw/source.sha256"
 cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
 git apply --no-index --check "$o/code/ma572-compact-posting-ranges.patch"
 git apply --no-index "$o/code/ma572-compact-posting-ranges.patch"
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
  GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA572NativePostingRanges$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$d/ma558/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
for k in base native; do
 cd "$o/$k"
 GOMAXPROCS=1 taskset -c "${cpus[0]}" "$o/raw/$k.test" -test.run '^TestMA562RealPlannerSketchParity$/^region$' -test.v -test.count=1 >"$o/raw/$k.planner.log" 2>&1
done
python3 "$d/ma563/code/compare.py" "$o/raw/base.planner.log" "$o/raw/native.planner.log" >"$o/raw/planner.tsv"
