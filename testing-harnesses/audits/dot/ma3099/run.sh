#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3099/run.exit || exit 0

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3099/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3099/src/;done
cp ma3099/lifetime_test.go ma3099/src/audit_lifetime_test.go
test ! -L ma3099/src/zeros3.go
python3 ma3099/clean.py "$owner" ma3099/tmp/unstamped.go
gofmt -w ma3099/tmp/unstamped.go ma3099/src/audit_lifetime_test.go
mkdir -p ma3099/stock
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3099/stock/;done
test ! -L ma3099/stock/zeros3.go || unlink ma3099/stock/zeros3.go
cp "$owner" ma3099/stock/zeros3.go
ln -sfn "$r/ma3099/src/audit_lifetime_test.go" ma3099/stock/audit_lifetime_test.go
(
 cd ma3099/stock
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_lifetime_test.go);$GOMAXPROCS"
 run_phase stock ../raw/stock.log env MA3099_EXPECT_HELD=1 go test -short -v -run '^TestMA3099ActualQueueTail$' -count=5 -timeout=480s
 test "$(grep -c 'MA3099 actual cut complete; retired-prefix-held=true' ../raw/stock.log)" = 5
)
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3099/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3099/raw/engine.blob ]] || [[ "$(git hash-object ma3099/src/zeros3.go)" != "$(cat ma3099/raw/engine.blob)" ]];then
 cp ma3099/tmp/unstamped.go ma3099/src/zeros3.go
 rm -f ma3099/raw/stamp.log.stamp.sha256
 (cd ma3099/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3099/src/zeros3.go >ma3099/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3099/src/zeros3.go || [[ $? == 1 ]]) >ma3099/sealed-df94-release-completed-root-queue-prefix.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3099/sealed-df94-release-completed-root-queue-prefix.patch >ma3099/raw/reapply.log
cmp "$tmp/zeros3.go" ma3099/src/zeros3.go
cd ma3099/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_lifetime_test.go);$GOMAXPROCS"
targets='^(TestMA3099ActualQueueTail|TestDF56OneBarrier|TestDF56FrameWriteFailure|TestDF56PanicReleasesSegment|TestDF75RootGroupCut|TestP1B_GroupCommit_.*|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=780s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=940s
for phase in focus race;do grep -q 'MA3099 actual cut complete; retired-prefix-held=false' "../raw/$phase.log"; done
grep -h -E 'MA3099 actual cut complete; retired-prefix-held=false|^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers|^--- PASS: TestDF75RootGroupCut' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
