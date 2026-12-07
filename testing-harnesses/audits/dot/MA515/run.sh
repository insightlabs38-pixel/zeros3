#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
o="$d/ma515"
exec 9>"$d/.small-native-compiler.lock"; flock 9
test -s "$d/ma511/raw/binary.sha256"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$d/ma511/extent/." "$o/$k/"
 cp "$o/code/ma515_packed_physical_linux_test.go" "$o/$k/"
done
cd "$o/native"
cp zeros3.go edit.tmp; mv edit.tmp zeros3.go
git apply --no-index --check "$o/code/ma515-resident-primary.patch"
git apply --no-index "$o/code/ma515-resident-primary.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
cp "$o/code/ma515_resident_primary_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data"
go="$d/toolchain/go/bin/go"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
"$go" test -v -run '^(TestDF45ProducerIdentity|TestMA515ResidentPrimaryExact|TestTier_LocatorPreferenceDifferential|TestPackRun_RangesMatchOrdinaryReads|TestPackRun_TiersAndLooseCopyPreference|TestDF21LocatorRunsDifferential)$' -count=1 >"$o/raw/exact.log" 2>&1
GOMAXPROCS=1 "$go" test -run '^$' -bench '^BenchmarkMA515Primary$' -benchtime=250ms -count=5 >"$o/raw/locator-bench.log" 2>&1
for k in base native alias alias native base; do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$go" test -run '^TestMA515PackedPhysical$' -v -count=1 >>"$o/raw/$k.bench.log" 2>&1
done
