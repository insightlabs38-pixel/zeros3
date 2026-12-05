#!/usr/bin/env bash
set -euo pipefail
# Run after all matched timing child processes have finished.
lr=$1; pack=$2; schedule=$3
test "$pack" = interleaved || test "$pack" = split || test "$pack" = probe
test "$schedule" = yes || test "$schedule" = no
q="$lr/qualified"
mkdir -p "$q"
cp "$lr/full/go.mod" "$lr/base/zeros3.go" "$q/"
find "$lr/full" -maxdepth 1 -name 'zeros3*_test.go' -print0 | xargs -0 -r -I{} ln -f {} "$q/"
(cd "$q"; git apply --check "$lr/patches/$pack.patch";git apply "$lr/patches/$pack.patch")
if [ "$schedule" = yes ];then
  (cd "$q";git apply --check "$lr/patches/warm-window.patch";git apply "$lr/patches/warm-window.patch")
fi
cp "$lr/code/compact_test.go" "$q/lr38_compact_test.go"
cp "$lr/code/concurrency_test.go" "$q/lr38_concurrency_test.go"
diff -u --label a/zeros3.go --label b/zeros3.go "$lr/base/zeros3.go" "$q/zeros3.go" >"$lr/patches/qualified.patch" || test "$?" = 1
(cd "$q"; go test -v -count=1 -timeout 10m -run '^TestLR38Compact(Concurrency|Slots)$|^TestDF(24PlanCacheExact|28WarmVerifyExact|32ParallelGenerateExact|32ParallelApplyExact)$') >"$lr/raw/qualified-tests.txt" 2>&1
(cd "$q"; go test -race -v -count=1 -timeout 10m -run '^TestLR38CompactConcurrency$|^TestDF(24PlanCacheExact|28WarmVerifyExact|32ParallelCancel)$') >"$lr/raw/qualified-race.txt" 2>&1
(cd "$q";go vet && echo PASS) >"$lr/raw/qualified-vet.txt" 2>&1
(cd "$q";go build -trimpath -o ../tmp/zeros3-lr38 zeros3.go;sha256sum zeros3.go ../tmp/zeros3-lr38) >"$lr/raw/standalone.sha256"
printf '%s %s\n' "$pack" "$schedule" >"$lr/raw/qualification-selection.txt"
