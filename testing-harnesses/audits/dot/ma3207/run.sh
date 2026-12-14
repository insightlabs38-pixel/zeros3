#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3207/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3204/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2650000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3207/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3207/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3207/src/$n";done
test ! -L ma3207/src/zeros3.go
python3 ma3207/generate.py "$owner" ma3207/tmp/unstamped.go
cp ma3207/native_test.go ma3207/src/audit_copy_point_context_test.go
gofmt -w ma3207/tmp/unstamped.go ma3207/src/audit_copy_point_context_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3207/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3207/raw/engine.blob ]] || [[ "$(git hash-object ma3207/src/zeros3.go)" != "$(cat ma3207/raw/engine.blob)" ]];then
 cp ma3207/tmp/unstamped.go ma3207/src/zeros3.go
 rm -f ma3207/raw/stamp.log.stamp.sha256
 (cd ma3207/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3207/src/zeros3.go >ma3207/raw/engine.blob
fi
old=ma3207/sealed-df9596-copy-point-inventory.patch
back=ma3207/reverse-df9596-copy-point-inventory.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3207/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3207/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3207/raw/reapply.log
cmp "$tmp/zeros3.go" ma3207/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3207/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3207 exact forward and inverse\n' >>ma3207/raw/reapply.log
cd ma3207/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_copy_point_context_test.go);$GOMAXPROCS"
targets='^(TestMA3207.*|TestAuthorityGCFailsClosedOnMissingBase|TestAuthoritySimilarityMultipartAndCopy|TestCopyObject_(CrossBucket|SameBucketZeroNewCASChunkBytes|MetadataDirectiveReplaceUsesNewMetadataZeroNewChunkBytes)|TestCopyObjectHTTP_SourceIf.*|TestRestore_(ZeroCopy_OverExistingCurrent|MissingHistoricalChunk_NoPartialMutation)|TestVersions_CopyObjectOverwriteCreatesHistory|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=650s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=720s
for p in focus race;do grep -q 'MA3207 exact point copy and restore layout=' "../raw/$p.log";done
grep -h 'MA3207 exact point copy and restore layout=' ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
