#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
o="$d/ma514"
exec 9>"$d/.small-native-compiler.lock"; flock 9
mkdir -p "$o/base"
if ! test -s "$o/base/zeros3.go"; then cp -al "$d/ma510/combined/." "$o/base/"; fi
for k in base native; do cp "$o/code/ma514_physical_view_linux_test.go" "$o/$k/"; done
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data"
go="$d/toolchain/go/bin/go"
cd "$o/native"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go > "$o/raw/source.sha256"
"$go" test -v -run '^(TestDF45ProducerIdentity|TestMA514DirectViewLifetime|TestMA497StreamCapacity|TestRepParquetParallelReplayIsExact)$' -count=1 >"$o/raw/ownership.log" 2>&1
for k in base native native base; do
 cd "$o/$k"
 GOMAXPROCS=1 "$go" test -v -run '^TestMA514PhysicalView$' -count=1 >>"$o/raw/$k.bench.log" 2>&1
done
cd "$o/native"
"$go" test -race -v -run '^(TestMA514DirectViewLifetime|TestMA497StreamCapacity|TestRepParquetParallelReplayIsExact)$' -count=1 >"$o/raw/race.log" 2>&1
