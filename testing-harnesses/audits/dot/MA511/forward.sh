#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root with MA510/MA502/MA506 harnesses}
test -s "$d/ma510/raw/binary.sha256"
test -s "$d/ma510/raw/source.sha256"
mkdir -p "$d/ma511"/{base,extent,raw}
exec 9>"$d/.small-native-compiler.lock"; flock 9
for v in base extent;do cp -al "$d/ma510/combined/." "$d/ma511/$v/";done
cd "$d/ma511/extent"
cp zeros3.go independent.go.tmp;mv independent.go.tmp zeros3.go
git apply --no-index --check "$d/ma502/code/ma502-zstd-frame-extent.patch"
git apply --no-index "$d/ma502/code/ma502-zstd-frame-extent.patch"
sha256sum zeros3.go >"$d/ma511/raw/before-id.sha256"
cp "$d/ma502/code/ma502_zstd_frame_ablation_test.go" "$d/ma504/code/ma504_multiblock_extent_test.go" .
for v in base extent;do cp "$d/ma506/code/ma506_conditioned_zstd_linux_test.go" "$d/ma511/$v/";done
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
cd "$d/ma511/extent"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$d/ma511/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$d/ma511/raw/source.sha256"
"$go" test -v -run '^(TestDF45ProducerIdentity|TestMA497StreamCapacity|TestMA502FrameMemoryParity|TestMA504MultiblockExtent|TestB10SSTKindRanges|TestMA503ZstdParseModes|TestMA486RecipeIdentity|TestRepParquetParallelReplayIsExact)$' -count=1 >"$d/ma511/raw/focused.log" 2>&1
for v in base extent extent base;do
 cd "$d/ma511/$v"; GOMAXPROCS=1 "$go" test -v -run '^TestMA506ConditionedZstd$' -count=1 >>"$d/ma511/raw/$v.bench.log" 2>&1
done
cd "$d/ma511/extent"
"$go" test -race -v -run '^(TestMA497StreamCapacity|TestMA502FrameMemoryParity|TestMA504MultiblockExtent|TestB10SSTKindRanges|TestRepParquetParallelReplayIsExact)$' -count=1 >"$d/ma511/raw/race.log" 2>&1
"$go" vet . >"$d/ma511/raw/vet.log" 2>&1
"$go" build -o "$d/ma511/raw/ma511-alone" zeros3.go >"$d/ma511/raw/build.log" 2>&1
(cd "$d/ma511/raw";sha256sum ma511-alone)> "$d/ma511/raw/binary.sha256"
