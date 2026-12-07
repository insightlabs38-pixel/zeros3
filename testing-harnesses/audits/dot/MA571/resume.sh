#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma571";top="$d/ma564"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR277_INPUT="$d/lr277/input"
go="$d/toolchain/go/bin/go"
(cd "$o/raw";sha256sum -c binaries.sha256)
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA571CursorReadAtParity|TestDF45ProducerIdentity|TestRepZ4ManagedEncoderFidelity)$' -test.v -test.count=1 >"$o/raw/exact-resume.log" 2>&1
for k in base native alias alias native base;do
 v="$k";test "$v" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA571ActualCLRHashing$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" >"$o/raw/summary.tsv"
