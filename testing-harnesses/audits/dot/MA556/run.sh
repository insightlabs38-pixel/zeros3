#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma556"; prior="$d/ma552"; top="$d/ma555"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
export MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data" MA538_INPUTS="$d/ma541/input" MA534_INPUTS="$d/ma541/input" MA541_RACE_SCOPE=small
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$top/native/." "$o/$k/"
 cp "$prior/code/ma552_native_plain_byte_array_test.go" "$o/$k/"
done
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma556-plain-array-after-field-view.patch"
git apply --no-index "$o/code/ma556-plain-array-after-field-view.patch"
sha256sum -c "$o/raw/pinned-pregen.sha256"
cp "$prior/code/ma552_plain_stream_control_test.go" .
cp "$o/code/ma556_signed_catalog_ranges_linux_test.go" .
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native;do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA552PlainByteArrayCursorParity|TestMA556SignedCatalogRanges|TestMA533SignedNativeRanges|TestDF45ProducerIdentity|TestRepParquetParallelReplayIsExact|TestMA486RecipeIdentity|TestMA537Layouts|TestMA554RowFramingParity|TestB10SSTKindRanges|TestMA519UnitReaderParity|TestMA504MultiblockExtent)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1; then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
   v="$k";test "$v" != alias || v=base
   cd "$o/$v"
   GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$o/raw/$v.test" -test.run '^TestMA552PhysicalProjection$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$prior/code/summarize.py" "$raw" MA552 >"$raw/summary.tsv"
done
cd "$o/native"
"$go" test -race -v -run '^(TestMA552PlainByteArrayCursorParity|TestMA556SignedCatalogRanges|TestMA537Layouts|TestMA554RowFramingParity|TestRepParquetParallelReplayIsExact)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma556-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma556-alone)> "$o/raw/standalone.sha256"
