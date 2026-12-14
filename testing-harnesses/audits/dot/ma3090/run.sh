#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3090/run.exit || exit 0

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3090/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3090/src/;done
cp ma3090/layout_test.go ma3090/src/audit_layout_test.go
test ! -L ma3090/src/zeros3.go && test ! -L ma3090/stock/zeros3.go
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3090/stock/;done
cp "$owner" ma3090/stock/zeros3.go
cp ma3090/src/audit_layout_test.go ma3090/stock/audit_layout_test.go
python3 ma3090/clean.py "$owner" ma3090/tmp/unstamped.go
gofmt -w ma3090/tmp/unstamped.go ma3090/src/audit_layout_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3090/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3090/raw/engine.blob ]] || [[ "$(git hash-object ma3090/src/zeros3.go)" != "$(cat ma3090/raw/engine.blob)" ]];then
 cp ma3090/tmp/unstamped.go ma3090/src/zeros3.go
 rm -f ma3090/raw/stamp.log.stamp.sha256
 (cd ma3090/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3090/src/zeros3.go >ma3090/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3090/src/zeros3.go || [[ $? == 1 ]]) >ma3090/sealed-df94-lean-root-commit-metadata.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3090/sealed-df94-lean-root-commit-metadata.patch >ma3090/raw/reapply.log
cmp "$tmp/zeros3.go" ma3090/src/zeros3.go
cd ma3090/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_layout_test.go);$GOMAXPROCS"
targets='^(TestMA3090WireAndSizing|TestDeleteObjects_.*|TestDF75RootGroupCut|TestP1B_GroupCommit_.*|TestDF56OneBarrier|TestDF56FrameWriteFailure|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=780s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=940s
for phase in focus race;do grep -q 'MA3090 exact wire digest=' "../raw/$phase.log"; done
grep -h -E 'MA3090 exact wire digest=|^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers|^--- PASS: TestDF75RootGroupCut' ../raw/{focus,race}.log >../raw/byte-proof.txt
(cd ../stock; export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_layout_test.go);$GOMAXPROCS";run_phase stock-build ../raw/stock-build.log go test -c -o ../tmp/stock-test)
run_phase candidate-build ../raw/candidate-build.log go test -c -o ../tmp/candidate-test
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../tmp/{stock,candidate}-test)"
run_phase pairing ../raw/pairing.log bash -c '
 for j in stock candidate candidate stock stock candidate;do
  printf "MA3090_BINARY=%s\n" "$j"
  "../tmp/$j-test" -test.v -test.run "^TestMA3090WireAndSizing$" -test.count=1 || exit "$?"
 done'
test "$(grep -c 'MA3090 exact wire digest=' ../raw/pairing.log)" = 6
test "$(grep -oE 'MA3090 exact wire digest=[0-9a-f]{64}' ../raw/pairing.log | sort -u | wc -l)" = 1
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
