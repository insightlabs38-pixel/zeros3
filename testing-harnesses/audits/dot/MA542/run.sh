#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma542"; before="$d/ma541"
exec 9>"$d/.small-native-compiler.lock"; flock 9
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$before/native/." "$o/$k/"
 cp "$o/code/ma542_signed_head_heap_linux_test.go" "$o/$k/"
done
(cd "$before/native"; sha256sum -c "$before/raw/source.sha256")
cd "$o/native"
cp "$before/native/zeros3.go" independent.tmp; mv independent.tmp zeros3.go
sha256sum -c "$before/raw/source.sha256"
git apply --no-index --check "$o/code/ma542-caller-owned-head.patch"
git apply --no-index "$o/code/ma542-caller-owned-head.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA538_INPUTS="$before/input" MA541_RACE_SCOPE=small
go="$d/toolchain/go/bin/go"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native;do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestNamespaceGenerationAgainstModel|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestListObjectsV2_LexicalOrderingAndUnicode)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA542ActualSignedHeadHeap$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" >"$o/raw/summary.tsv"
