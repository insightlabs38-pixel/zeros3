#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}
o="$d/ma516"
exec 9>"$d/.small-native-compiler.lock"; flock 9
mkdir -p "$o/native"
test -s "$d/ma511/raw/binary.sha256"
test -s "$o/native/zeros3.go" || cp -al "$d/ma511/extent/." "$o/native/"
cp "$o/code/ma516_residual_profile_linux_test.go" "$o/native/"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data"
go="$d/toolchain/go/bin/go"
cd "$o/native"
sha256sum -c "$d/ma511/raw/source.sha256"
"$go" test -c -o "$o/raw/audit.test" > "$o/raw/build.log" 2>&1
for lane in har-16-uncompressed.parquet:plain har-128-zstd.parquet:model har-128-zstd.parquet:unaffected har-561-uncompressed.parquet:plain;do
  p="$o/raw/${lane/:/_}"; mkdir -p "$p"
  GOMAXPROCS=1 MA516_CELL="$lane" MA516_ARTIFACTS="$p" "$o/raw/audit.test" -test.run '^TestMA516ResidualProfile$' -test.memprofilerate=8192 -test.v >"$p/results.log" 2>&1
  "$go" tool pprof -top -cum -nodecount=18 "$o/raw/audit.test" "$p/cpu.pb.gz" > "$p/cpu-top.log" 2>&1
  for k in alloc_space alloc_objects;do
    "$go" tool pprof -top -cum -nodecount=18 -sample_index="$k" -base="$p/baseline.pb.gz" "$o/raw/audit.test" "$p/end.pb.gz" >"$p/$k-top.log" 2>&1
  done
done
