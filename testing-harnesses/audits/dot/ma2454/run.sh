#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2454/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2454/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
. ./run-tools/run_build_phase.sh
export AUDIT_BUILD_TMP="$tmp"
for n in 2446 2451;do test "$(cat ma$n/run.exit)" = 0;done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2454/src/; done
rm -f ma2454/src/zeros3.go
cp "$base/zeros3.go" ma2454/src/
python3 ma2441/generate.py ma2454/src/zeros3.go "$tmp/parts.go"
python3 ma2446/select.py ma2454/src/zeros3.go "$tmp/parts.go" ma2454/src/stock_pages_test.go
python3 ma2449/generate.py ma2454/src/zeros3.go "$tmp/snaps.go"
python3 ma2451/select.py ma2454/src/zeros3.go "$tmp/snaps.go" ma2454/src/stock_snapshot_test.go
gofmt -w ma2454/src/zeros3.go
python3 ma2454/combine.py ma2454/src/zeros3.go
cp ma2446/src/{ma2446_test.go,page_fixtures_test.go} ma2454/src/
cp ma2451/src/{ma2451_test.go,snapshot_fixture_test.go} ma2454/src/
gofmt -w ma2454/src/{zeros3,ma2446_test,page_fixtures_test,stock_pages_test,ma2451_test,snapshot_fixture_test,stock_snapshot_test}.go
cp ma2454/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2454/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2454/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2454/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2454/src/zeros3.go || [[ $? == 1 ]]) >ma2454/df84-85-immutable-page-compare-bundle.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2454/df84-85-immutable-page-compare-bundle.patch
cmp "$tmp/zeros3.go" ma2454/src/zeros3.go
mkdir -p ma2454/src/testdata/{fb10,fb11}
test "$(git hash-object ma2446/fixture/part-index.bin.hex)" = 46bcfef9ea6d78e2449b77d1adeebd4ce3fac441
test "$(git hash-object ma2446/fixture/part-leaf.bin.hex)" = 2ae799756b9ad6b11373283672e983a37f8b48b6
test "$(git hash-object ma2451/fixture/snapshot-index.hex)" = 197430559abffa4ace07084d7336e7144c4f5a41
cp ma2446/fixture/{part-index.bin.hex,part-leaf.bin.hex} ma2454/src/testdata/fb10/
cp ma2451/fixture/snapshot-index.hex ma2454/src/testdata/fb11/
cd ma2454/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2446_test.go ma2451_test.go *_fixtures_test.go snapshot_fixture_test.go stock_*_test.go testdata/fb10/*.hex testdata/fb11/*.hex "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2446MultipartPagePublication|MA2451SharedSnapshotPageNoOverwrite|DF45ProducerIdentity|FB10PartPageGoldens|FB10PartPageReplayAndReconciliation|FB10PartPageMultipleLeaves|FB10MultipartFrontierExact|FB11SnapshotPageIndexGolden|FB11SnapshotPagesAndPortableCompatibility|FB11SnapshotPageSweepRandomized|FB11DeltaChangesOnly)$' -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2446MultipartPagePublication|MA2451SharedSnapshotPageNoOverwrite|FB10PartPageReplayAndReconciliation|FB11SnapshotPagesAndPortableCompatibility|FB11DeltaChangesOnly)$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 audit_linux_build_phase "$arch" "../raw/build-$arch.log"
done
printf '0\n' >../run.exit
