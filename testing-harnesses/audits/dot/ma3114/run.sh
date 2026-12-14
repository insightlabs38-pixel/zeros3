#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3114/run.exit || exit 0
test "$(cat ma3106/run.exit)" = 0

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3114/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3044/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3114/src/;done
cp ma3114/persisted_test.go ma3114/src/audit_persisted_test.go
test ! -L ma3114/src/zeros3.go
python3 ma3114/clean.py "$owner" ma3114/tmp/unstamped.go
gofmt -w ma3114/tmp/unstamped.go ma3114/src/audit_persisted_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3114/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3114/raw/engine.blob ]] || [[ "$(git hash-object ma3114/src/zeros3.go)" != "$(cat ma3114/raw/engine.blob)" ]];then
 cp ma3114/tmp/unstamped.go ma3114/src/zeros3.go
 rm -f ma3114/raw/stamp.log.stamp.sha256
 (cd ma3114/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3114/src/zeros3.go >ma3114/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3114/src/zeros3.go || [[ $? == 1 ]]) >ma3114/sealed-df94-stream-persisted-history-roots.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3114/sealed-df94-stream-persisted-history-roots.patch >ma3114/raw/reapply.log
cmp "$tmp/zeros3.go" ma3114/src/zeros3.go
cd ma3114/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_persisted_test.go);$GOMAXPROCS"
targets='^(TestMA3114ExactHistoryRootReports|TestDF49Graph.*|TestDF82Graph.*|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=1000s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1200s
for p in focus race;do
 grep -q 'MA3114 exact persisted mark reports=9' "../raw/$p.log"
 grep -q '^--- PASS: TestDF82GraphRepresentationRoots' "../raw/$p.log"
 grep -q '^--- PASS: TestDF49GraphDamageWithinRotation' "../raw/$p.log"
done
grep -h -E 'MA3114 exact|^--- PASS: Test(DF82GraphRepresentationRoots|DF49GraphDamageWithinRotation)' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
