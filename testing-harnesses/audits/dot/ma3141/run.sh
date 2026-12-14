#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3141/run.exit || exit 0
test "$(cat ma3132/run.exit)" = 0
test "$(cat ma3121/run.exit)" = 0

. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3141/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3141/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3141/src/$n"
done
sed s/ma3132BindScrubTargets/bindScrubRepairPacks/g ma3132/bind_test.go >ma3141/src/audit_binding_test.go
cp ma3141/alloc_test.go ma3141/src/audit_alloc_test.go
test ! -L ma3141/src/zeros3.go
python3 ma3141/clean.py "$owner" ma3141/tmp/unstamped.go
gofmt -w ma3141/tmp/unstamped.go ma3141/src/audit_binding_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3141/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3141/raw/engine.blob ]] || [[ "$(git hash-object ma3141/src/zeros3.go)" != "$(cat ma3141/raw/engine.blob)" ]];then
 cp ma3141/tmp/unstamped.go ma3141/src/zeros3.go
 rm -f ma3141/raw/stamp.log.stamp.sha256
 (cd ma3141/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3141/src/zeros3.go >ma3141/raw/engine.blob
fi
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3141/src/zeros3.go || [[ $? == 1 ]]) >ma3141/sealed-df9596-bounded-repair-inventory.patch
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <ma3141/sealed-df9596-bounded-repair-inventory.patch >ma3141/raw/reapply.log
cmp "$tmp/zeros3.go" ma3141/src/zeros3.go
cd ma3141/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_{binding,alloc}_test.go);$GOMAXPROCS"
targets='^(TestMA3132BindRepairInventory|TestMA3141BindingBytes|TestFB07.*|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
for p in focus race;do
 grep -q 'MA3132 exact inventory binding cases=8' "../raw/$p.log"
 grep -q '^--- PASS: TestFB07PhysicalRepairPublicationCut' "../raw/$p.log"
done
grep -h -E 'MA3132 exact|MA3141 valid binding|^--- PASS: TestFB07(TargetedPhysicalRepair|PhysicalRepairPublicationCut|PhysicalRepairRecode|ScrubPhysicalDamageAndResume)' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
