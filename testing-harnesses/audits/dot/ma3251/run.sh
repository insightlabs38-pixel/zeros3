#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3251/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3231 ma3246 ma3250;do test "$(cat "$stage/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3251/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3251/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3251/src/$n";done
test ! -L ma3251/src/zeros3.go
python3 ma3231/generate.py "$owner" ma3251/tmp/expiry-unstamped.go
python3 ma3246/generate.py ma3251/tmp/expiry-unstamped.go ma3251/tmp/unstamped.go
for src in ma3246/src/audit_{multipart_root_proof,shared_expiry_maintenance}_test.go ma3231/src/audit_expiry_{selector,ack_cut,tail_cut}_test.go ma3250/src/audit_packed_expiry_reclaim_test.go;do
 cp "$src" ma3251/src/
done
gofmt -w ma3251/tmp/unstamped.go ma3251/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3251/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3251/raw/engine.blob ]] || [[ "$(git hash-object ma3251/src/zeros3.go)" != "$(cat ma3251/raw/engine.blob)" ]];then
 cp ma3251/tmp/unstamped.go ma3251/src/zeros3.go
 rm -f ma3251/raw/stamp.log.stamp.sha256
 (cd ma3251/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3251/src/zeros3.go >ma3251/raw/engine.blob
fi
old=ma3251/sealed-df9596-multipart-maintenance.patch
back=ma3251/reverse-df9596-multipart-maintenance.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3251/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3251/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3251/raw/reapply.log
cmp "$tmp/zeros3.go" ma3251/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3251/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3251 exact forward and inverse\n' >>ma3251/raw/reapply.log
cd ma3251/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3246ExactMultipartReach|TestMA3238ActualLooseExpiryReclaim|TestMA3250PackedExpiryReclaim|TestMA3231(JournalSelectionAndSmallSets|CancelAtSync|GroupedMaintenanceKeepsSharedParts)|TestMA3226(ExpiryWatermarkCut|J2AfterSyncBeforeApply)|TestMA3229ExpiryPhysicalPrefixCuts|TestFB05MultipartExpiryScopeAndRetry|TestAuthorityGCFailsClosedOnMissingBase|TestF27J2SealedUnknownRecordTypeFailsClosed|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=420s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=470s
for p in focus race;do
 test "$(grep -c 'MA3246 exact multipart checks' "../raw/$p.log")" = 2
 grep -q 'MA3238 exact physical-before=' "../raw/$p.log"
 test "$(grep -c 'MA3250 split target=' "../raw/$p.log")" = 2
 test "$(grep -c 'MA3229 exact cut=' "../raw/$p.log")" = 8
 grep -q 'MA3231 exact grouped maintenance expired=16' "../raw/$p.log"
done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
