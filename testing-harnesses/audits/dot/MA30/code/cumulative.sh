#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd); native=$(realpath "${1:?DF33 test root with LR18 native harness}")
previous=$(realpath "${2:?LR19 candidate working area}")
export MA30_TAR="$previous/native-fixtures/wide" MA30_FIXTURES="$root/native-fixtures" MA30_SQLITE="$root/field.db"
export LR19_FIXTURES="$previous/native-fixtures" LR19_EXPECT_COMPACT=yes LR18_WIRES="${3:?MA28 stock bundle fixture directory}" LR18_NATIVE_WIRES="${4:?LR18 writer fixture directory}"
opts=rangebuf,onehint,hitlen,cache-account,sql-page,sql-node,sql-small,car-late-index,car-slice,car-geometry,car-sparse,car-eager,borrow-last,borrow-virtual
python3 variants.py "$previous/candidate.go" variants/cumulative.go "$opts"
"${go%/*}/gofmt" -w variants/cumulative.go
python3 - "$native" "$root" "$previous" <<'PY' > variants/cumulative.json
import json,sys
n,r,p=sys.argv[1:]
paths={'zeros3.go':r+'/variants/cumulative.go','ma30_native_test.go':r+'/native_test.go','ma30_tar_fixture_test.go':r+'/tar_fixture_test.go','ma30_extra_native_test.go':r+'/extra_native_test.go','lr19_native_test.go':p+'/native_test.go'}
print(json.dumps({'Replace':{n+'/'+x:y for x,y in paths.items()}}))
PY
(cd "$native"; "$go" test -overlay="$root/variants/cumulative.json" -count=1 -v -run '^(TestMA30ExactNative|TestMA30SignedRanges|TestLR19NativeExact|TestLR18FullProof)$' .)
