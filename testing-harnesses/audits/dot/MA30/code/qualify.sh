#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd)
native=$(realpath "${1:?native DF33 root project}")
export MA30_TAR="${2:?LR19 native wide TAR fixture}" MA30_FIXTURES="${MA30_FIXTURES:-$root/native-fixtures}" MA30_SQLITE="${MA30_SQLITE:-$root/field.db}"
selected=${MA30_SELECTED:-borrow}
dir=variants
fullbind(){
 python3 - "$native" "$root" "$1" <<'PY'
import json,sys
n,r,s=sys.argv[1:]
print(json.dumps({'Replace':{n+'/zeros3.go':s,n+'/ma30_native_test.go':r+'/native_test.go',n+'/ma30_tar_fixture_test.go':r+'/tar_fixture_test.go',n+'/ma30_extra_native_test.go':r+'/extra_native_test.go',n+'/ma30_healthy_range_test.go':r+'/healthy_range_test.go'}}))
PY
}
fullbind "$root/zeros3.go" > "$dir/q-stock.json"
fullbind "$root/$dir/$selected.go" > "$dir/q-final.json"
python3 variants.py zeros3.go "$dir/skip-only.go" cache-account,skip-warm
"${go%/*}/gofmt" -w "$dir/skip-only.go"
fullbind "$root/$dir/skip-only.go" > "$dir/q-skip.json"
exec > >(tee raw/qualification.log) 2>&1
"$go" version
sha256sum zeros3.go "$dir/$selected.go" "$dir/$selected.test"
(cd "$native"; "$go" test -overlay="$root/$dir/q-final.json" -count=1 -v -timeout=6m -run '^(TestMA30(ExactNative|VerifiedCacheLength|NativeBoundaries|PackedBorrowLifetime|PrefetchAccounting|SignedRanges)|TestRep(S3TranscriptIdenticalInEveryMode|VirtualComponentDescriptor|ConcurrentReadsMixedTiers|ConcurrentPutsAndReads|SharedVirtualComponentAcrossRoots|KindMatrixRoundTrip|WireGoldenAndRoundTrip))$' .
 "$go" test -overlay="$root/$dir/q-final.json" -race -count=1 -v -timeout=6m -run '^(TestMA30(VerifiedCacheLength|NativeBoundaries|PackedBorrowLifetime|PrefetchAccounting|SignedRanges)|TestRep(ConcurrentReadsMixedTiers|ConcurrentPutsAndReads|SharedVirtualComponentAcrossRoots))$' .
 "$go" vet -overlay="$root/$dir/q-final.json" .
 "$go" test -overlay="$root/$dir/q-final.json" -run '^$' -fuzz '^FuzzMA30HealthyCARRange$' -fuzztime=10s -parallel=2 .
 if "$go" test -overlay="$root/$dir/q-stock.json" -count=1 -v -run '^TestMA30PrefetchAccounting$' . > "$root/raw/stock-prefetch-accounting.log" 2>&1; then
   echo 'expected stock accounting regression did not occur'; exit 1
 fi
 grep -q 'retained .* versus charged' "$root/raw/stock-prefetch-accounting.log"
 "$go" test -overlay="$root/$dir/q-skip.json" -v -count=1 -run '^TestMA30(PrefetchAccounting|ExactNative)$' . > "$root/raw/skip-control.log" 2>&1
)
"$go" build -o "$dir/standalone" "$dir/$selected.go"
sha256sum "$dir/standalone"
echo QUALIFICATION_PASS
