#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2409/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2409/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
. ./run-tools/run_build_phase.sh
export AUDIT_BUILD_TMP="$tmp"
for n in 2403 2404; do test "$(cat ma$n/run.exit)" = 0; done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2409/src/; done
rm -f ma2409/src/zeros3.go
cp "$base/zeros3.go" ma2409/src/
python3 ma2403/generate.py ma2409/src/zeros3.go
python3 ma2401/generate.py ma2409/src/zeros3.go
python3 ma2404/generate.py ma2409/src/zeros3.go
python3 ma2403/generate-test.py "$base/zeros3.go" ma2400/ma2400_test.go ma2409/src/ma2403_test.go
cp ma2404/ma2404_test.go ma2409/src/
gofmt -w ma2409/src/{zeros3,ma2403_test,ma2404_test}.go
cp ma2409/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2409/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2409/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2409/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2409/src/zeros3.go || [[ $? == 1 ]]) >ma2409/df84-85-optimizer-partitions-and-local-snapshots.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2409/df84-85-optimizer-partitions-and-local-snapshots.patch
cmp "$tmp/zeros3.go" ma2409/src/zeros3.go
cd ma2409/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2403_test.go ma2404_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2403ExactPartitionSlab|MA2404(ExactSnapshotLayout|OptimizeRecordMatches)|B7OptimizeMultiBase|DF3CompiledOptimizer|DF41ReleaseAfterCollection|DF43OptimizeOutcomeExact|DF45ProducerIdentity)$' -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2403ExactPartitionSlab|MA2404(ExactSnapshotLayout|OptimizeRecordMatches)|B7OptimizeMultiBase)$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 audit_linux_build_phase "$arch" "../raw/build-$arch.log"
done
printf '0\n' >../run.exit
