#!/bin/bash
# Usage: bash reproduce-df81-read-path-portfolio.sh BASELINE_DIR OUTPUT_DIR [LR631_CORPUS]
# Invoke from the published audit directory; pass a pristine pinned ZeroS3 checkout.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
base="$(cd "${1:?pristine ZeroS3 checkout}" && pwd)"
mkdir -p "${2:?empty output directory}"
out="$(cd "$2" && pwd)"
test -z "$(ls -A "$out")"
test "$(git hash-object "$base/zeros3.go")" = 35aa81b3156f777d4d929b35fd3ea93998caff60
cp "$base"/{go.mod,zeros3.go,*_test.go} "$out/"
patch --batch --fuzz=0 -d "$out" -p1 <"$here/df81-read-path-portfolio.patch"
test "$(git hash-object "$out/zeros3.go")" = dc22ad814717c76615ae7c1e3ae7244212e35a29
test "${3:-}" != "" || exit 0
export LR631_CORPUS="$(cd "$3" && pwd)"
cp "$here/../MA2053/ma2053_test.go" "$here/../MA2063/ma2063_test.go" "$here/../MA2078/ma2078_test.go" "$here/../MA2070/ma2070_test.go" "$out/"
cp "$here/../LR651/"lr651{,_match}_test.go "$out/"
(cd "$out"; go test -short -run '^Test(MA2053ReleaseEnvelopeAndLayout|MA2063SignedReleaseLifecycle|MA2078NativeFrameBudget|MA2070DictionaryViewShape|DF45ProducerIdentity)$' -count=1)
