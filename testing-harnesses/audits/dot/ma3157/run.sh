#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for dep in 3122 3126 3134 3141 3145 3146;do
 [[ "$(cat "ma$dep/run.exit" 2>/dev/null)" == 0 ]] || { echo "Waiting for MA$dep"; exit 75; }
done
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3157/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3157/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
export MA3145_FIXTURES="$r" MA3146_FIXTURES="$r"
printf "%s  %s\n" 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9 lr752/tmp/cmake-4.2.3.tar.gz |sha256sum -c
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3157/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3157/src/$n"
done
cp ma3116/point_test.go ma3157/src/audit_point_test.go
cp ma3126/dispatch_test.go ma3157/src/audit_dispatch_test.go
python3 ma3126/clean.py "$owner" ma3157/tmp/dispatch-only.go ma3157/src/audit_dispatch_owner_test.go
cp ma3112/graph_test.go ma3157/src/audit_shared_test.go
cp ma3114/persisted_test.go ma3157/src/audit_persisted_test.go
sed s/ma3132BindScrubTargets/bindScrubRepairPacks/g ma3132/bind_test.go >ma3157/src/audit_binding_test.go
cp ma3141/alloc_test.go ma3157/src/audit_alloc_test.go
cp ma3145/oracle_test.go ma3157/src/audit_pricing_test.go
python3 ma3145/clean.py "$owner" ma3157/tmp/pricing-only.go ma3157/src/audit_pricing_owner_test.go
python3 ma3146/controls.py ma3157/src
cp ma3120/history_pages_test.go ma3157/src/audit_fixture_pages_test.go
test ! -L ma3157/src/zeros3.go
python3 ma3157/compose.py "$owner" ma3157/tmp/unstamped.go >ma3157/raw/compose.log
gofmt -w ma3157/tmp/unstamped.go ma3157/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3157/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3157/raw/engine.blob ]] || [[ "$(git hash-object ma3157/src/zeros3.go)" != "$(cat ma3157/raw/engine.blob)" ]];then
 cp ma3157/tmp/unstamped.go ma3157/src/zeros3.go
 rm -f ma3157/raw/stamp.log.stamp.sha256
 (cd ma3157/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=240s)
 git hash-object ma3157/src/zeros3.go >ma3157/raw/engine.blob
fi
patchfile=ma3157/sealed-df9596-independent-audit-portfolio.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3157/src/zeros3.go || [[ $? == 1 ]]) >"$patchfile"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$patchfile" >ma3157/raw/reapply.log
cmp "$tmp/zeros3.go" ma3157/src/zeros3.go
patch -R --batch --fuzz=0 "$tmp/zeros3.go" <"$patchfile" >>ma3157/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
cd ma3157/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go ../../lr735/raw/archives.sha256);$GOMAXPROCS"
targets='^(TestMA3112ExactSharedEpochs|TestMA3114ExactHistoryRootReports|TestMA3116.*|TestMA3126ExactNativeAndV1|TestMA3132BindRepairInventory|TestMA3141BindingBytes|TestMA3145OwnerPricingExact|TestMA3146ReleaseWarmLifetime|TestFB07.*|TestFB08NativeControlSignedAndBounded|TestAuthorityNativeClosureTransferAndInterruption|TestReplicate_SourceDescriptor_.*|TestDF24PlanCacheExact|TestDF45ProducerIdentity|TestDF49Graph.*|TestDF53PredictedTrialsExact|TestDF82Graph.*|TestDF95FirstSearch|TestDF96.*|TestVersions_FullLifecycleAcrossRestart)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=1100s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1400s
proof='MA3116 exact persisted version lookups=240|MA3126 exact signed native envelopes=2 v1 descriptors=12|MA3114 exact persisted mark reports=9|MA3112 exact history marks and unchanged report roots=6|MA3132 exact inventory binding cases=8|MA3145 exact staged/existing CDC comparisons=8|MA3146 exact held-out graph comparisons=8|^--- PASS: TestFB07PhysicalRepairPublicationCut'
for p in focus race;do
 test "$(grep -Ec "$proof" "../raw/$p.log")" = 8
done
grep -h -E "$proof" ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
