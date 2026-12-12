#!/bin/bash
# Usage: bash reproduce-df81-reader-and-grouped-journal-portfolio.sh BASELINE_DIR OUTPUT_DIR [LR631_CORPUS]
# Invoke from the published audit directory; pass a pristine pinned ZeroS3 checkout.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
base="$(cd "${1:?pristine ZeroS3 checkout}" && pwd)"
mkdir -p "${2:?empty output directory}"
out="$(cd "$2" && pwd)"
test -z "$(ls -A "$out")"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
cp "$base"/{go.mod,zeros3.go,*_test.go} "$out/"
patch --batch --fuzz=0 -d "$out" -p1 <"$here/df81-reader-and-grouped-journal-portfolio.patch"
test "$(git hash-object "$out/zeros3.go")" = 8f2af38601ba8526d128dbda001d0175506d8e21
test "$(git hash-object "$out/zeros3_df42_test.go")" = e94c9ffeb7ff6e0edba7010c5b7e0e0d20f33bcd
test "${3:-}" != "" || exit 0
export LR631_CORPUS="$(cd "$3" && pwd)"
cp "$here/../MA2053/ma2053_test.go" "$here/../MA2063/ma2063_test.go" "$here/../MA2087/ma2087_test.go" "$here/../MA2070/ma2070_test.go" "$here/../MA2078/ma2078_test.go" "$here/../ma2095/ma2095_test.go" "$here/../ma2105/ma2105_test.go" "$here/../ma2106/ma2106_test.go" "$here/../ma2113/ma2113_test.go" "$here/../ma2117/ma2117_test.go" "$here/../ma2123/ma2123_test.go" "$here/../ma2127/ma2127_test.go" "$here/../ma2135/ma2135_test.go" "$out/"
cp "$here/../LR651/"lr651{,_match}_test.go "$out/"
(cd "$out"; go test -short -run '^Test(MA2053ReleaseEnvelopeAndLayout|MA2063SignedReleaseLifecycle|MA2087OffsetWidthBoundaries|MA2070DictionaryViewShape|MA2078NativeFrameBudget|MA2095AuthorityPieceCapsAndIdentity|MA2105LazyPinWorkerExact|MA2106BoundedLazyHistories|MA2113SealedJ1Exact|MA2117ProducerStampedSourceExact|MA2123ShortSealWriterExact|MA2127SealVerificationOrder|MA2135AuthorityTailAcrossRealGroupRollover|B9GroupedLifecycle|B9MixedLegacyAndGrouped|B9ConcurrentGrouped|DF40SealRoundTrip|DF40SealConcurrent|DF50ConcurrentPurge|DF42WindowedShared|DF45ProducerIdentity)$' -count=1)
