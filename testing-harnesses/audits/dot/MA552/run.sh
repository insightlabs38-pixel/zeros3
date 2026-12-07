#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma552"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
export MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
if test "${MA552_COMPARE_EXISTING:-0}" = 1; then
 (cd "$o/raw";sha256sum -c binaries.sha256)
 (cd "$o/native";sha256sum -c "$o/raw/source.sha256")
else
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$d/ma541/native/." "$o/$k/"
 cp "$o/code/ma552_native_plain_byte_array_test.go" "$o/$k/"
done
cd "$o/native";sha256sum -c "$d/ma541/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma552-plain-byte-array-no-offsets.patch"
git apply --no-index "$o/code/ma552-plain-byte-array-no-offsets.patch"
sha256sum -c "$o/raw/pinned-pregen.sha256"
cp "$o/code/ma552_plain_stream_control_test.go" .
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native;do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
fi
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA552PlainByteArrayCursorParity|TestDF45ProducerIdentity|TestRepParquetParallelReplayIsExact|TestMA486RecipeIdentity|TestB10SSTKindRanges|TestMA519UnitReaderParity|TestMA504MultiblockExtent)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k";test "$v" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA552PhysicalProjection$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" MA552 >"$o/raw/summary.tsv"
