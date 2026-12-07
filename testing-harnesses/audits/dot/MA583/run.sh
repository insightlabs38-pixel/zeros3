#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma583";p="$d/ma576"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
export MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$p/native/." "$o/$k/"
 cp "$o/code/ma583_signed_base_recipe_linux_test.go" "$o/$k/"
done
cd "$o/base";sha256sum -c "$p/raw/source.sha256"
cd "$o/native"
cp "$o/code/ma583_view_limits_linux_test.go" .
if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
 sha256sum -c "$p/raw/source.sha256"
 cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
 git apply --no-index "$o/code/ma583-prepared-auth-base-parquet.patch"
 sha256sum -c "$o/raw/pinned-pregen.sha256"
 ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
 sha256sum zeros3.go >"$o/raw/source.sha256"
fi
for k in base native;do cd "$o/$k";"$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1;done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA583OneRequestAndBudget|TestDF45ProducerIdentity|TestC2StructuredDeltaBasesUseNativeRanges|TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA486RecipeIdentity)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  v="$k";test "$k" != alias || v=base
  cd "$o/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status;exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA583SignedStructuredBaseRecipe$' -test.v -test.count=1 >>"$raw/$k.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
cd "$o/native"
"$go" test -race -v -run '^TestMA583OneRequestAndBudget$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma583-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma583-alone)> "$o/raw/standalone.sha256"
