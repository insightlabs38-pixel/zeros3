#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma557"
exec 9>"$d/.small-native-compiler.lock";flock 9
(cd "$o/raw";sha256sum -c binaries.sha256)
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR273_INPUTS="$d/lr254/input"
export MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA538_INPUTS="$d/ma541/input" MA534_INPUTS="$d/ma541/input" MA541_RACE_SCOPE=small
go="$d/toolchain/go/bin/go"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
   v="$k";test "$v" != alias || v=base
   cd "$o/$v"
   GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA557ActualWholeVerifyHeap$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
cd "$o/native";sha256sum -c "$o/raw/source.sha256"
"$o/raw/native.test" -test.run '^(TestMA533SignedNativeRanges|TestMA554RowFramingParity|TestMA486RecipeIdentity|TestRepParquetParallelReplayIsExact|TestNamespaceCheckpointRejectsInvalidInterior)$' -test.v -test.count=1 >"$o/raw/regression.log" 2>&1
"$go" test -race -v -run '^(TestVerify_DeepWholeObjectDigest.*|TestP3_DeepVerifyFindsCorruptionBetweenPasses|TestP3_DeepVerifyFindsCorruptionInjectedMidScan)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" test -race -v -run '^TestMA557ActualWholeVerifyHeap$/^(curl-raw-pack|lua-block-pack)$' -count=1 >"$o/raw/race-packs.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma557-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma557-alone)> "$o/raw/standalone.sha256"
