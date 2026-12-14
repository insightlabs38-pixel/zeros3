#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3211/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma2414/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3211/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2800MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3211/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3211/src/$n";done
test ! -L ma3211/src/zeros3.go
python3 ma3211/generate.py "$owner" ma3211/tmp/unstamped.go
python3 ma2410/generate-test.py "$owner" ma2407/ma2407_test.go ma3211/src/audit_multipart_part_test.go
python3 ma2411/generate-test.py "$owner" ma2408/ma2408_test.go ma3211/src/audit_multipart_cursor_test.go
cp ma2414/ma2414_test.go ma3211/src/audit_multipart_pair_test.go
gofmt -w ma3211/tmp/unstamped.go ma3211/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3211/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3211/raw/engine.blob ]] || [[ "$(git hash-object ma3211/src/zeros3.go)" != "$(cat ma3211/raw/engine.blob)" ]];then
 cp ma3211/tmp/unstamped.go ma3211/src/zeros3.go
 rm -f ma3211/raw/stamp.log.stamp.sha256
 (cd ma3211/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3211/src/zeros3.go >ma3211/raw/engine.blob
fi
old=ma3211/sealed-df9596-multipart-bounded-pages.patch
back=ma3211/reverse-df9596-multipart-bounded-pages.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3211/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3211/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3211/raw/reapply.log
cmp "$tmp/zeros3.go" ma3211/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3211/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3211 exact forward and inverse\n' >>ma3211/raw/reapply.log
cd ma3211/src
export LR631_CORPUS="$r/lr621/corpus"
sha256sum -c "$LR631_CORPUS/checks-2328.sha256" --status 2>/dev/null || (cd "$LR631_CORPUS"; sha256sum -c checks-2328.sha256)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go "$LR631_CORPUS/checks-2328.sha256");$GOMAXPROCS"
targets='^Test(MA2410PartPagePreservesOrder|MA2411ExactCursorFilter|ListParts_Pagination(|_InvalidQueryValues|_RestartThenPaginate|_OverwrittenPartNoDuplicate)|ListMultipartUploads_(Pagination_(Matrix|SameKeyMultipleUploadIDs_PageSplit|CommonPrefixBoundary|RestartStableOrdering)|Scale_1200Traversal)|Multipart_Concurrency_DifferentPartNumbersAllSurvive|DF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=430s
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2410PartPagePreservesOrder|MA2411ExactCursorFilter|ListParts_Pagination_OverwrittenPartNoDuplicate|ListMultipartUploads_Pagination_CommonPrefixBoundary|Multipart_Concurrency_DifferentPartNumbersAllSurvive)$' -count=1 -timeout=300s
for p in focus race;do grep -q '^--- PASS: TestMA2410PartPagePreservesOrder' "../raw/$p.log";grep -q '^--- PASS: TestMA2411ExactCursorFilter' "../raw/$p.log";done
grep -h -E '^--- PASS: (TestMA2410PartPagePreservesOrder|TestMA2411ExactCursorFilter)' ../raw/{focus,race}.log >../raw/byte-proof.txt
run_phase parts-bench ../raw/parts-bench.log go test -short -run '^$' -bench '^BenchmarkMA2414Clean(Part|Upload)Page$' -benchmem -benchtime=65ms -count=3 -timeout=220s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
