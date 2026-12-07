#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma557";top="$d/ma555"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR273_INPUTS="$d/lr254/input"
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$top/native/." "$o/$k/"
 cp "$o/code/ma557_maintenance_heap_linux_test.go" "$o/$k/"
done
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma557-reuse-fresh-packed-verify-scratch.patch"
git apply --no-index "$o/code/ma557-reuse-fresh-packed-verify-scratch.patch"
sha256sum -c "$o/raw/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native;do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestVerify_DeepWholeObjectDigest.*|TestP3_DeepVerifyFindsCorruptionBetweenPasses|TestP3_DeepVerifyFindsCorruptionInjectedMidScan)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k";test "$v" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA557ActualWholeVerifyHeap$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" >"$o/raw/summary.tsv"
