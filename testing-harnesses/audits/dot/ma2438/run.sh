#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2438/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2438/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
. ./run-tools/run_build_phase.sh
export AUDIT_BUILD_TMP="$tmp"
for n in 2414 2416 2428 2435 2436; do test "$(cat ma$n/run.exit)" = 0; done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2438/src/; done
rm -f ma2438/src/zeros3.go
cp "$base/zeros3.go" ma2438/src/
python3 ma2410/generate.py ma2438/src/zeros3.go
python3 ma2411/generate.py ma2438/src/zeros3.go
python3 ma2416/generate.py ma2438/src/zeros3.go
python3 ma2421/generate.py ma2438/src/zeros3.go
python3 ma2430/generate.py ma2438/src/zeros3.go --clean
python3 ma2423/generate.py ma2438/src/zeros3.go
python3 ma2436/extract.py ma2438/src/zeros3.go ma2438/src/stock_proven_test.go
python3 ma2410/generate-test.py "$base/zeros3.go" ma2407/ma2407_test.go ma2438/src/ma2410_test.go
python3 ma2411/generate-test.py "$base/zeros3.go" ma2408/ma2408_test.go ma2438/src/ma2411_test.go
python3 ma2416/generate-test.py "$base/zeros3.go" ma2413/ma2413_test.go ma2438/src/ma2416_test.go
for k in 2421 2423 2428 2435; do cp "ma$k/ma${k}_test.go" ma2438/src/; done
gofmt -w ma2438/src/{zeros3,ma2410_test,ma2411_test,ma2416_test,ma2421_test,ma2423_test,ma2428_test,ma2435_test,stock_proven_test}.go
cp ma2438/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2438/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2438/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2438/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2438/src/zeros3.go || [[ $? == 1 ]]) >ma2438/df84-85-multipart-qualified-portfolio.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2438/df84-85-multipart-qualified-portfolio.patch
cmp "$tmp/zeros3.go" ma2438/src/zeros3.go
cd ma2438/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma*_test.go stock_proven_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2410PartPagePreservesOrder|MA2411ExactCursorFilter|MA2416ExactMultipartETag|MA2421ScopedMultipartTotals|MA2423ProvenMultipartRefs|MA2428WideTotalsConcurrentReplacement|MA2435SignedMultipartWireBytes|DF45ProducerIdentity|FB02_MultipartChecksums|FB05MultipartExpiryScopeAndRetry|FB10PartPageReplayAndReconciliation|FB10MultipartFrontierExact|FB10MultipartReplacedPredecessorUsesReader|ListParts_Pagination_RestartThenPaginate|ListMultipartUploads_(Pagination_CommonPrefixBoundary|Scale_1200Traversal)|Multipart_(Concurrency_DifferentPartNumbersAllSurvive|HappyPath_TwoParts_GetHeadRangeCopy)|GC_MultipartSurvivesGC_ThenCompletes)$' -count=1 -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2416ExactMultipartETag|MA2428WideTotalsConcurrentReplacement|MA2435SignedMultipartWireBytes|FB10MultipartFrontierExact|GC_MultipartSurvivesGC_ThenCompletes|ListMultipartUploads_Pagination_CommonPrefixBoundary|Multipart_Concurrency_DifferentPartNumbersAllSurvive)$' -count=1 -timeout=180s
for arch in amd64 arm64; do
 audit_linux_build_phase "$arch" "../raw/build-$arch.log"
done
printf '0\n' >../run.exit
