#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd)
native=$(realpath "${1:?DF33 root package}")
export LR19_FIXTURES="${LR19_FIXTURES:-$root/native-fixtures}" LR19_EXPECT_COMPACT=yes
python3 - "$root/candidate.json" "$root/signed_test.go" "$native/lr19_signed_test.go" <<'PY' > qualified.json
import json,sys
d=json.load(open(sys.argv[1]));d['Replace'][sys.argv[3]]=sys.argv[2];print(json.dumps(d))
PY
exec > >(tee raw/qualification.log) 2>&1
"$go" version
sha256sum zeros3.go candidate.go patches/compact-root-after-ma29.patch
(cd "$native"; "$go" test -overlay="$root/qualified.json" -count=1 -v -timeout=6m -run '^(TestLR19(NativeExact|NativeViewUsesFullProof|SignedWide)|TestRep(S3TranscriptIdenticalInEveryMode|LifecycleChain|VirtualComponentDescriptor|ConcurrentReadsMixedTiers|ConcurrentPutsAndReads|SharedVirtualComponentAcrossRoots|UpgradeLevelsDoNotMoveUntilFirstRoot|KindMatrixRoundTrip))$' .
 "$go" test -overlay="$root/qualified.json" -race -count=1 -v -timeout=6m -run '^(TestLR19(NativeExact|NativeViewUsesFullProof|SignedWide)|TestRep(ConcurrentReadsMixedTiers|ConcurrentPutsAndReads|SharedVirtualComponentAcrossRoots))$' -bench '^BenchmarkLR19Native$/^wide$/^Warm4K$' -benchtime=40x .
 "$go" vet -overlay="$root/qualified.json" .
)
"$go" build -o root-view-standalone candidate.go
sha256sum root-view-standalone
echo QUALIFICATION_PASS
