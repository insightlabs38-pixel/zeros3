#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma593";p="$d/ma585"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data" MA551_FIXTURES="$d/ma551/frozen"
go="$d/toolchain/go/bin/go"
for a in base native;do
 mkdir -p "$o/$a"; test -s "$o/$a/zeros3.go"||cp -al "$p/native/." "$o/$a/"
 cd "$o/$a"
 cp "$o/code/ma589_concurrent_signed_linux_test.go" .
 cp "$d/ma583/code/ma583_signed_base_recipe_linux_test.go" .
 cp "$o/code/ma593_request_layout_linux_test.go" .
 if test "$a" = native;then
  cp "$o/code/ma593_optional_budget_linux_test.go" .
  cp "$o/code/ma593_optional_narrow_linux_test.go" .
  if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
   sha256sum -c "$p/raw/source.sha256"
   cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
   git apply --no-index "$o/code/ma593-compose-optional-wide-slot-above-ma585.patch"
   sha256sum -c "$o/raw/pinned-pregen.sha256"
   ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
   sha256sum zeros3.go >"$o/raw/source.sha256"
  fi
 else
  sha256sum -c "$p/raw/source.sha256"
 fi
 "$go" test -c -o "$o/raw/$a.test" >"$o/raw/$a.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)>"$o/raw/binaries.sha256"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));assert len(a)>1;print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/raw/twoCPU-panel-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  v=$k;test "$k" != alias||v=base
  cd "$o/$v"
  GOMAXPROCS=2 taskset -c "${cpus[0]},${cpus[1]}" "$o/raw/$v.test" -test.run '^(TestMA589ConcurrentSignedRecipe|TestMA593RequestLayout)$' -test.v -test.count=1 >>"$raw/$k.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw">"$raw/summary.tsv"
done
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA593NoSmallRecipeAdmission|TestMA593OneRequestAndBudget|TestC2StructuredDeltaBasesUseNativeRanges|TestMA580ActualSnapshotGraph|TestVerify_DeepWholeObjectDigest.*|TestSnapshotRestore_DeepVerifyGreenAfterRestore|TestDF49Graph.*|TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA486RecipeIdentity|TestDF45ProducerIdentity)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
"$go" test -race -v -run '^(TestMA589ConcurrentSignedRecipe|TestMA593OneRequestAndBudget|TestMA593NoSmallRecipeAdmission|TestDF49GraphSnapshotDelete)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma593-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma593-alone) >"$o/raw/standalone.sha256"
