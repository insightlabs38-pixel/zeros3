#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma554";prior="$d/ma551";top="$d/ma541"
exec 9>"$d/.small-native-compiler.lock"; flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA538_INPUTS="$top/input" MA534_INPUTS="$top/input" MA541_RACE_SCOPE=small MA551_FIXTURES="$prior/frozen"
go="$d/toolchain/go/bin/go"
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$top/native/." "$o/native/"
cd "$o/native";sha256sum -c "$top/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma554-proof-only-framing.patch"
git apply --no-index "$o/code/ma554-proof-only-framing.patch"
sha256sum -c "$o/raw/pinned-pregen.sha256"
cp "$o/code/ma554_row_framing_parity_test.go" .
cp "$prior/code/ma551_namespace_payload_cost_linux_test.go" .
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
"$go" test -c -o "$o/raw/native.test" >"$o/raw/compile.log" 2>&1
sha256sum "$o/raw/native.test" >"$o/raw/binaries.sha256"
(cd "$prior/raw";sha256sum -c frozen-binaries.sha256)
names='^(TestMA554RowFramingParity|TestDF45ProducerIdentity|TestMA534FrontcodedPoints|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationDamage|TestNamespaceGenerationHashChain|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestNamespaceCheckpointRejectsInvalidInterior|TestListObjectsV2_LexicalOrderingAndUnicode)$'
"$o/raw/native.test" -test.run "$names" -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/frozen-$i";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1; then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
   exe="$o/raw/native.test";cd "$o/native"
   if test "$k" != native; then exe="$prior/raw/base.frozen.test";cd "$prior/base";fi
   GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status; exec "$@"' _ "$exe" -test.run '^TestMA551NamespacePayloadCost$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$prior/code/summarize_frozen.py" "$raw" >"$raw/summary.tsv"
done
(cd "$MA551_FIXTURES";find . -type f -print0|LC_ALL=C sort -z|xargs -0 sha256sum | sha256sum)> "$o/raw/fixture-after.sha256"
cmp "$prior/raw/fixture-before.sha256" "$o/raw/fixture-after.sha256"
