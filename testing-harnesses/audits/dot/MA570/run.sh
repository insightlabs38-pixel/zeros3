#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma570";top="$d/ma564";ref="$d/ma561"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA551_FIXTURES="$d/ma551/frozen" LR273_INPUTS="$d/lr254/input"
export MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$top/native/." "$o/$k/"
 cp "$o/code/ma561_verify_refs_heap_linux_test.go" "$o/$k/"
done
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma570-composed-verify-manifest-vector.patch"
git apply --no-index "$o/code/ma570-composed-verify-manifest-vector.patch"
sha256sum -c "$o/raw/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native;do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestP3_DeepVerifyFindsCorruptionBetweenPasses|TestVerify_DeepWholeObjectDigest.*|TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA554RowFramingParity|TestMA486RecipeIdentity)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  v="$k";test "$k" != alias || v=base
  cd "$o/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA561NativeVerifyRefs$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$ref/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
cd "$o/native"
"$o/raw/native.test" -test.run '^TestMA557ActualWholeVerifyHeap$' -test.v -test.count=1 >"$o/raw/composed-pack-control.log" 2>&1
"$go" test -race -v -run '^(TestP3_DeepVerifyFindsCorruptionBetweenPasses|TestVerify_DeepWholeObjectDigest.*|TestMA554RowFramingParity)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma570-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma570-alone)> "$o/raw/standalone.sha256"
