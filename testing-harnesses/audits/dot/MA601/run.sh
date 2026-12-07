#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma601";p="$r/overlays/MA598"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA522_DATA="$r/parquet-recovery/ma522" MA550_DATA="$r/parquet-recovery/ma550"
cmp "$r/parquet-recovery/ma550.tsv" "$r/overlays/MA550/catalogs.tsv"
(cd "$MA522_DATA";sha256sum -c "$r/overlays/MA522/dictionary-input.sha256")
for v in base native;do
 mkdir -p "$o/$v";test -s "$o/$v/zeros3.go"||cp -al "$r/retire-resume/reserve/." "$o/$v/"
 cd "$o/$v";cp "$r/retire-resume/reserve/zeros3.go" one.go.tmp;mv one.go.tmp zeros3.go
 cp "$o/code/ma601_signed_linux_test.go" "$p/ma593_request_layout_linux_test.go" .
 if test "$v" = native;then
  cp "$p/ma593_optional_budget_linux_test.go" "$p/ma593_optional_narrow_linux_test.go" .
  git apply --no-index "$o/code/ma601-wide-gate-before-original-dispatch.patch"
  sha256sum -c "$o/pinned-pregen.sha256"
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 else
  echo 'f4ab6c88a3e544ea241334bc60b19dfcad6b46353e2f00b356c48ca8d4b22e38  zeros3.go'|sha256sum -c
 fi
 sha256sum zeros3.go >"$o/$v.source.sha256"
 go test -c -o "$o/$v.test" >"$o/$v.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 log="$o/panel-$i";mkdir -p "$log"
 order=(base native alias alias native base);if test "$i" = 1;then order=(alias native base base native alias);fi
 for a in "${order[@]}";do
  v="$a";test "$a" != alias||v=base;cd "$o/$v"
  GOMAXPROCS=2 taskset -c "${cpus[0]},${cpus[1]}" "$o/$v.test" -test.run '^(TestMA601ConcurrentSignedRecipe|TestMA593RequestLayout)$' -test.v -test.count=1 >>"$log/$a.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$log" >"$log/summary.tsv"
done
cd "$o/native"
"$o/native.test" -test.run '^(TestMA593OneRequestAndBudget|TestMA593NoSmallRecipeAdmission|TestC2StructuredDeltaBasesUseNativeRanges|TestDF45ProducerIdentity|TestDF49Graph.*)$' -test.v -test.count=1 >"$o/scoped.log" 2>&1
