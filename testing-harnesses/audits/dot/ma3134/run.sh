#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3134/run.exit || exit 0
test "$(cat ma3114/run.exit)" = 0
test "$(cat ma3121/run.exit)" = 0

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3134/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3134/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3134/src/$n"
done
cp ma3112/graph_test.go ma3134/src/audit_shared_test.go
cp ma3114/persisted_test.go ma3134/src/audit_persisted_test.go
test ! -L ma3134/src/zeros3.go
python3 ma3134/compose.py "$owner" ma3134/tmp/unstamped.go
gofmt -w ma3134/tmp/unstamped.go ma3134/src/audit_{shared,persisted}_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3134/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3134/raw/engine.blob ]] || [[ "$(git hash-object ma3134/src/zeros3.go)" != "$(cat ma3134/raw/engine.blob)" ]];then
 cp ma3134/tmp/unstamped.go ma3134/src/zeros3.go
 rm -f ma3134/raw/stamp.log.stamp.sha256
 (cd ma3134/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3134/src/zeros3.go >ma3134/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3134/src/zeros3.go || [[ $? == 1 ]]) >ma3134/sealed-df9596-checked-history-roots.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3134/sealed-df9596-checked-history-roots.patch >ma3134/raw/reapply.log
cmp "$tmp/zeros3.go" ma3134/src/zeros3.go
cd ma3134/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_{shared,persisted}_test.go);$GOMAXPROCS"
targets='^(TestMA3112ExactSharedEpochs|TestMA3114ExactHistoryRootReports|TestDF49Graph.*|TestDF82Graph.*|TestDF45ProducerIdentity|TestDF95FirstSearch|TestDF96BackgroundLoadsProbeOnly)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=1000s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1200s
for p in focus race;do
 grep -q 'MA3112 exact history marks and unchanged report roots=6' "../raw/$p.log"
 grep -q 'MA3114 exact persisted mark reports=9 small=3 wide=6' "../raw/$p.log"
done
grep -h -E 'MA311[24] exact|^--- PASS: Test(DF49GraphDamageWithinRotation|DF82GraphRepresentationRoots|DF95FirstSearch|DF96BackgroundLoadsProbeOnly)' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
