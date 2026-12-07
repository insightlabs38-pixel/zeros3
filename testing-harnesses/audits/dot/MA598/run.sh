#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/signed-resume";p="$r/overlays/MA598"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA522_DATA="$r/parquet-recovery/ma522" MA550_DATA="$r/parquet-recovery/ma550"
cmp "$r/parquet-recovery/ma550.tsv" "$r/overlays/MA550/catalogs.tsv"
(cd "$MA522_DATA";sha256sum -c "$r/overlays/MA522/dictionary-input.sha256")
for v in base native;do
 mkdir -p "$o/$v";test -s "$o/$v/zeros3.go"||cp -al "$r/retire-resume/base/." "$o/$v/"
 cd "$o/$v";cp "$r/chain50/zeros3.go" one.go.tmp;mv one.go.tmp zeros3.go
 cp "$p/ma598_concurrent_signed_linux_test.go" "$p/ma593_request_layout_linux_test.go" .
 if test "$v" = native;then
  cp "$p/ma593_optional_budget_linux_test.go" "$p/ma593_optional_narrow_linux_test.go" .
  git apply --no-index "$p/compose-optional-wide-slot.patch"
  echo '1453406ce7afef7acf83dd53425a715d16781232c6e2457fcf6f07391d952b3f  zeros3.go'|sha256sum -c
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 else
  echo 'ce61f6f9048012082fe0db480bc6780c1ca3b0edeb481841a12e3a48502fc4f3  zeros3.go'|sha256sum -c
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
  GOMAXPROCS=2 taskset -c "${cpus[0]},${cpus[1]}" "$o/$v.test" -test.run '^(TestMA598ConcurrentSignedRecipe|TestMA593RequestLayout)$' -test.v -test.count=1 >>"$log/$a.log" 2>&1
 done
 python3 "$p/summarize.py" "$log" >"$log/summary.tsv"
done
cd "$o/native"
"$o/native.test" -test.run '^(TestMA593OneRequestAndBudget|TestMA593NoSmallRecipeAdmission|TestC2StructuredDeltaBasesUseNativeRanges|TestDF45ProducerIdentity|TestDF49Graph.*)$' -test.v -test.count=1 >"$o/scoped.log" 2>&1
