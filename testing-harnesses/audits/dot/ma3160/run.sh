#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat ma3151/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3160/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3160/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3160/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3160/src/$n"
done
cp ma3151/native_test.go ma3160/src/audit_repair_staging_test.go
cp ma3160/remote_test.go ma3160/src/audit_remote_staging_test.go
test ! -L ma3160/src/zeros3.go
python3 ma3151/generate.py "$owner" ma3160/tmp/unstamped.go ma3160/src/audit_repair_stock_test.go ma3160/src/audit_repair_candidate_test.go
gofmt -w ma3160/tmp/unstamped.go ma3160/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3160/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3160/raw/engine.blob ]] || [[ "$(git hash-object ma3160/src/zeros3.go)" != "$(cat ma3160/raw/engine.blob)" ]];then
 cp ma3160/tmp/unstamped.go ma3160/src/zeros3.go
 rm -f ma3160/raw/stamp.log.stamp.sha256
 (cd ma3160/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3160/src/zeros3.go >ma3160/raw/engine.blob
fi
patchfile=ma3160/sealed-df9596-lazy-local-repair-stage.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3160/src/zeros3.go || [[ $? == 1 ]]) >"$patchfile"
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <"$patchfile" >ma3160/raw/reapply.log
cmp "$tmp/zeros3.go" ma3160/src/zeros3.go
cd ma3160/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3151ExactStagingBytes|TestMA3160RemoteEagerCopyIsKept|TestFB07.*|TestDF22RemoteOffloadReadRecallCollect|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
proof='MA3151 exact paired staging lanes=2|MA3160 exact remote staging controls=2|^--- PASS: TestFB07PhysicalRepairPublicationCut'
for p in focus race;do test "$(grep -Ec "$proof" "../raw/$p.log")" = 3;done
grep -h -E "$proof|MA3160_LANE|MA3151_LANE" ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
