#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma587";p="$d/ma583"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
(cd "$p/raw";sha256sum -c binaries.sha256)
mkdir -p "$o/native"; test -s "$o/native/zeros3.go"||cp -al "$p/native/." "$o/native/"
cd "$o/native"
cp "$o/code/ma587_small_recipe_control_linux_test.go" .
if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
 sha256sum -c "$p/raw/source.sha256"
 cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
 git apply --no-index "$o/code/ma587-bypass-small-parquet-heads.patch"
 sha256sum -c "$o/raw/pinned-pregen.sha256"
 ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
 sha256sum zeros3.go >"$o/raw/source.sha256"
fi
"$go" test -c -o "$o/raw/native.test" >"$o/raw/native.compile.log" 2>&1
sha256sum "$o/raw/native.test" "$p/raw/base.test">"$o/raw/binaries.sha256"
"$o/raw/native.test" -test.run '^(TestMA587NoSmallRecipeAdmission|TestMA583OneRequestAndBudget|TestDF45ProducerIdentity|TestC2StructuredDeltaBasesUseNativeRanges|TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA486RecipeIdentity)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  test "$k" = native && pair="$o" && v=native || { pair="$p";v=base; }
  cd "$pair/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$pair/raw/$v.test" -test.run '^TestMA583SignedStructuredBaseRecipe$' -test.count=1 -test.v >>"$raw/$k.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw">"$raw/summary.tsv"
done
cd "$o/native"
"$go" test -race -v -run '^(TestMA587NoSmallRecipeAdmission|TestMA583OneRequestAndBudget)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma587-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma587-alone)> "$o/raw/standalone.sha256"
