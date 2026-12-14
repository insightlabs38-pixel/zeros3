#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3109/run.exit || exit 0
for dep in ma3084 ma3090 ma3096 ma3097 ma3099 ma3102 ma3107;do test "$(cat "$dep/run.exit")" = 0;done

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3109/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3109/src/;done
for q in 3084:queue 3090:layout 3096:roster 3097:boundary 3099:lifetime 3102:response 3107:roster; do
 n="${q%:*}"; f="${q#*:}"
 cp "ma$n/${f}_test.go" "ma3109/src/audit_${n}_test.go"
done
test ! -L ma3109/src/zeros3.go
python3 ma3109/compose.py "$owner" ma3109/tmp/unstamped.go >ma3109/raw/compose.log
test "$(grep -c MA3109 ma3109/raw/compose.log)" = 7
gofmt -w ma3109/tmp/unstamped.go ma3109/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3109/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3109/raw/engine.blob ]] || [[ "$(git hash-object ma3109/src/zeros3.go)" != "$(cat ma3109/raw/engine.blob)" ]];then
 cp ma3109/tmp/unstamped.go ma3109/src/zeros3.go
 rm -f ma3109/raw/stamp.log.stamp.sha256
 (cd ma3109/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3109/src/zeros3.go >ma3109/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3109/src/zeros3.go || [[ $? == 1 ]]) >ma3109/sealed-df94-transaction-and-bulk-delete-portfolio.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3109/sealed-df94-transaction-and-bulk-delete-portfolio.patch >ma3109/raw/reapply.log
cmp "$tmp/zeros3.go" ma3109/src/zeros3.go
cd ma3109/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3084SubmissionWait|TestMA3090WireAndSizing|TestMA3096ConcurrentUnits|TestMA3097DefiniteNoWrite|TestMA3099ActualQueueTail|TestMA3102.*|TestMA3107BoundedUnits|TestDeleteObjects_.*|TestFB02_DeleteObjectsBodyChecksum|TestFB04_DeleteObjectsSyncCount|TestDF56OneBarrier|TestDF56FrameWriteFailure|TestDF56PanicReleasesSegment|TestDF75RootGroupCut|TestP1B_GroupCommit_.*|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=1100s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1300s
for phase in focus race;do
 grep -q 'MA3084 exact grouped completion' "../raw/$phase.log"
 grep -q 'MA3090 native request bytes=224' "../raw/$phase.log"
 grep -q 'MA3090 exact wire digest=b4d855f4b61f9b0c6d9188e3690ebce2b8a1c67331fd7a0fcc3121e11d7d5c29' "../raw/$phase.log"
 grep -q 'MA3096 exact authenticated members=18' "../raw/$phase.log"
 grep -q 'MA3097 exact definite-not-written guard' "../raw/$phase.log"
 grep -q 'MA3099 actual cut complete; retired-prefix-held=false' "../raw/$phase.log"
 grep -q 'MA3102 exact signed XML=72' "../raw/$phase.log"
 grep -q 'MA3107 exact bounded authenticated members=18' "../raw/$phase.log"
done
grep -h -E 'MA(3084 exact|3090 exact|3096 exact|3097 exact|3099 actual|3102 exact|3107 exact)|^--- PASS: Test(DeleteObjects_HistoryPruneGC|P1B_GroupCommit_LeaderPanicDoesNotStrandFollowers|DF75RootGroupCut)' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
