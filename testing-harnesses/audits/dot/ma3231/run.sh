#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3231/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3221 ma3225 ma3226 ma3229;do test "$(cat "$stage/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3231/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3231/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3231/src/$n";done
test ! -L ma3231/src/zeros3.go
python3 ma3231/generate.py "$owner" ma3231/tmp/unstamped.go
python3 ma3231/build-test.py "$owner" ma3225/ma3225_test.go ma3231/src/audit_signed_expiry_contention_test.go
cp ma3231/native_test.go ma3231/src/audit_expiry_selector_test.go
sed 's/ma3221ExpireCandidates/expireMultipartGrouped/g' ma3226/ma3226_test.go >ma3231/src/audit_expiry_ack_cut_test.go
sed 's/ma3221ExpireCandidates/expireMultipartGrouped/g' ma3229/ma3229_test.go >ma3231/src/audit_expiry_tail_cut_test.go
gofmt -w ma3231/tmp/unstamped.go ma3231/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3231/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3231/raw/engine.blob ]] || [[ "$(git hash-object ma3231/src/zeros3.go)" != "$(cat ma3231/raw/engine.blob)" ]];then
 cp ma3231/tmp/unstamped.go ma3231/src/zeros3.go
 rm -f ma3231/raw/stamp.log.stamp.sha256
 (cd ma3231/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3231/src/zeros3.go >ma3231/raw/engine.blob
fi
old=ma3231/sealed-df9596-j2-bounded-multipart-expiry.patch
back=ma3231/reverse-df9596-j2-bounded-multipart-expiry.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3231/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3231/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3231/raw/reapply.log
cmp "$tmp/zeros3.go" ma3231/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3231/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3231 exact forward and inverse\n' >>ma3231/raw/reapply.log
cd ma3231/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3231(JournalSelectionAndSmallSets|CancelAtSync|GroupedMaintenanceKeepsSharedParts)|TestMA3226(ExpiryWatermarkCut|J2AfterSyncBeforeApply)|TestMA3229ExpiryPhysicalPrefixCuts|TestDF45ProducerIdentity|TestFB05MultipartExpiryScopeAndRetry|TestF27J2SealedUnknownRecordTypeFailsClosed)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=430s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=450s
run_phase pressure ../raw/pressure.log go test -v -run '^TestMA3231SignedContention$' -count=1 -timeout=340s
test "$(grep -c 'MA3231 delay_ns=' ../raw/pressure.log)" = 24
for p in focus race;do
 test "$(grep -c 'MA3231 exact eligibility' "../raw/$p.log")" = 10
 test "$(grep -c 'MA3231 exact cancel' "../raw/$p.log")" = 2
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
