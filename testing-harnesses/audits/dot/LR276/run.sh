#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr276"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native" "$o/owned-ext4-temp"
test "$(stat -f -c %T "$o/owned-ext4-temp")" = ext2/ext3
test -s "$o/native/zeros3.go" || cp -al "$d/lr274/native/." "$o/native/"
cd "$o/native";sha256sum -c "$d/lr274/raw/source.sha256"
cp "$o/code/lr276_verify_cpu_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR273_INPUTS="$d/lr254/input" LR276_OUT="$o/raw" TMPDIR="$o/owned-ext4-temp"
go="$d/toolchain/go/bin/go"
"$go" test -c -o "$o/raw/lr276.test" >"$o/raw/compile.log" 2>&1
sha256sum "$o/raw/lr276.test" >"$o/raw/binary.sha256"
GOMAXPROCS=1 "$o/raw/lr276.test" -test.run '^TestLR276VerifyCPU$' -test.v -test.count=1 >"$o/raw/phase.log" 2>&1
for f in curl lua;do
 p="$o/raw/$f.cpu.pprof"
 "$go" tool pprof -tags "$o/raw/lr276.test" "$p" >"$o/raw/$f.tags.txt" 2>&1
 for phase in reachability packs whole;do
  "$go" tool pprof -top -nodecount=20 -tagfocus="verify_phase=$phase" "$o/raw/lr276.test" "$p" >"$o/raw/$f.$phase.top.txt" 2>&1
 done
done
