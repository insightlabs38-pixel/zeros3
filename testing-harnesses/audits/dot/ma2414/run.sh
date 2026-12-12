#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2414/run.exit ] || exit 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2414/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
. ./run-tools/run_build_phase.sh
export AUDIT_BUILD_TMP="$tmp"
for n in 2410 2411; do test "$(cat ma$n/run.exit)" = 0; done
base="$PWD/recovery-df84-85-1e83878"
if [ ! -s "$base/zeros3_df85_test.go" ]; then python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json "$base"; fi
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2414/src/; done
rm -f ma2414/src/zeros3.go
cp "$base/zeros3.go" ma2414/src/
python3 ma2410/generate.py ma2414/src/zeros3.go
python3 ma2411/generate.py ma2414/src/zeros3.go
python3 ma2410/generate-test.py "$base/zeros3.go" ma2407/ma2407_test.go ma2414/src/ma2410_test.go
python3 ma2411/generate-test.py "$base/zeros3.go" ma2408/ma2408_test.go ma2414/src/ma2411_test.go
cp ma2414/ma2414_test.go ma2414/src/
gofmt -w ma2414/src/{zeros3,ma2410_test,ma2411_test,ma2414_test}.go
cp ma2414/src/zeros3.go "$tmp/unsealed.go"
launcher="$(bash run-tools/pinned-producer-df84-85-launcher.sh "$base" "$PWD/run-tools/pinned-producer-cache")"
(cd ma2414/src; ZEROS3_PRODUCER_UPDATE=1 "$launcher" -test.v -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >ma2414/raw/producer.log 2>&1
normalize(){ sed -e '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' -e '/^\/\/ BEGIN rgProducerSums$/,/^\/\/ END rgProducerSums$/d' "$1"; }
cmp <(normalize ma2414/src/zeros3.go) <(normalize "$tmp/unsealed.go")
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2414/src/zeros3.go || [[ $? == 1 ]]) >ma2414/df84-85-multipart-bounded-pages-and-cursors.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2414/df84-85-multipart-bounded-pages-and-cursors.patch
cmp "$tmp/zeros3.go" ma2414/src/zeros3.go
cd ma2414/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2410_test.go ma2411_test.go ma2414_test.go "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2410PartPagePreservesOrder|MA2411ExactCursorFilter|ListParts_Pagination(|_InvalidQueryValues|_RestartThenPaginate|_OverwrittenPartNoDuplicate)|ListMultipartUploads_(Pagination_(Matrix|SameKeyMultipleUploadIDs_PageSplit|CommonPrefixBoundary|RestartStableOrdering)|Scale_1200Traversal)|Multipart_Concurrency_DifferentPartNumbersAllSurvive|DF45ProducerIdentity)$' -count=1 -timeout=250s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2410PartPagePreservesOrder|MA2411ExactCursorFilter|ListParts_Pagination_OverwrittenPartNoDuplicate|ListMultipartUploads_Pagination_CommonPrefixBoundary|Multipart_Concurrency_DifferentPartNumbersAllSurvive)$' -count=1 -timeout=150s
run_phase pair-bench ../raw/pair-bench.log go test -short -run '^$' -bench '^BenchmarkMA2414Clean(Part|Upload)Page$' -benchmem -benchtime=90ms -count=5 -timeout=180s
grep -q '^BenchmarkMA2414CleanPartPage/' ../raw/pair-bench.log
grep -q '^BenchmarkMA2414CleanUploadPage/' ../raw/pair-bench.log
for arch in amd64 arm64; do
 audit_linux_build_phase "$arch" "../raw/build-$arch.log"
done
printf '0\n' >../run.exit
