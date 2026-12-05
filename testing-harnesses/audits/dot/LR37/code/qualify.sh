#!/bin/bash
set -euo pipefail
test -s raw/native-prealloc.receipt
test -s raw/native-scale.receipt
cmp raw/native-stock.receipt raw/native-prealloc.receipt
cmp raw/native-stock.receipt raw/native-scale.receipt
test "$(grep -c 'LR37LEGACY ' raw/native-scale.txt)" = 2
test "$(grep -c 'LR37ENVELOPE ' raw/native-scale.txt)" = 4
mkdir -p tmp/qualify
cp base/zeros3.go tmp/qualify/
(cd tmp/qualify;git apply --check ../../patches/df39-prealloc.patch;git apply ../../patches/df39-prealloc.patch;sha256sum zeros3.go)
cp tmp/qualify/zeros3.go full/zeros3.go
cp code/codec.go full/lr37_codec_test.go
(
 cd full
 go test -v -count=1 -timeout 8m -run '^TestDF24PlanCache(Exact|ApplyEquivalent|Incremental|Restart|Damage|Evict|Params|CannotHideRot)$|^TestDF28PlanCache(Retention|ScopedKeeps|Upgrade|YieldsToPayload)$|^TestLR37(NativeEnvelope|ShortControls)$'
 go test -race -count=1 -timeout 6m -run '^TestDF24PlanCache(Exact|Restart|Damage)$|^TestLR37(NativeEnvelope|ShortControls)$'
) >raw/qualify-prealloc.txt 2>&1
