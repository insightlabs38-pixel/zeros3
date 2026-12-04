#!/usr/bin/env bash
set -euo pipefail
engine=$(realpath "${1:?native DF33 root test tree}")
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH"
export GOMAXPROCS=4
root=$(pwd)
q="$root/raw/qualification.log"
exec > >(tee "$q") 2>&1
"$go" version
sha256sum zeros3.go variants/{final.go,native-final.test} patches/final.patch
(cd "$engine";
 "$root/variants/native-final.test" -test.count=1 -test.v -test.timeout=6m -test.run '^(TestMA29|TestRep(WireGoldenAndRoundTrip|RootNamesAndTemp|KindMatrixRoundTrip|ReconstructFraming|CatalogAmbiguityAndOrderIndependence|LifecycleChain|SharedChildAcrossFormatsAndRootLifecycle|SharedVirtualComponentAcrossRoots|MerkleRevisionChainSections|SnapshotRetainsRepresentation|CopyObjectAndMultipart|ConcurrentReadsMixedTiers|ConcurrentPutsAndReads|S3TranscriptIdenticalInEveryMode|KindLifecycleMatrix)$)'
 "$go" test -overlay="$root/variants/overlay-final.json" -race -count=1 -v -timeout=6m -run '^(TestMA29|TestRep(CatalogAmbiguityAndOrderIndependence|ConcurrentReadsMixedTiers|ConcurrentPutsAndReads|SharedVirtualComponentAcrossRoots|MerkleRevisionChainSections|S3TranscriptIdenticalInEveryMode)$)' .
 "$go" vet -overlay="$root/variants/overlay-final.json" .
)
mkdir -p run-final
cp go.mod ma29_test.go root_test.go run-final/
ln -sf ../variants/final.go run-final/zeros3.go
(cd run-final; "$go" test -run '^$' -fuzz '^FuzzMA29HealthyRecipe$' -fuzztime=8s -parallel=2)
"$go" build -o variants/standalone-final variants/final.go
sha256sum variants/standalone-final
echo QUALIFICATION_PASS
