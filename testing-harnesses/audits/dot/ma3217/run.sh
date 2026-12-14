#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3217/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3203 ma3209 ma3211;do
 test "$(cat "$stage/run.exit")" = 0
 test "$(git hash-object "$stage/src/zeros3.go")" = "$(cat "$stage/raw/engine.blob")"
done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3217/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3217/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3217/src/$n";done
ln -sfn "$r/ma3187/src/testdata" ma3217/src/
ln -sfn "$r/ma3186/src/zeros3_fb02_fuzz_test.go" ma3217/src/
test ! -L ma3217/src/zeros3.go
python3 ma3217/generate.py ma3203/src/zeros3.go ma3217/tmp/unstamped.go
for f in ma3203/src/audit_*_test.go;do cp "$f" ma3217/src/;done
cp ma3209/native_test.go ma3217/src/audit_point_walk_test.go
cp ma3211/src/audit_multipart_part_test.go ma3217/src/
cp ma3211/src/audit_multipart_cursor_test.go ma3217/src/
gofmt -w ma3217/tmp/unstamped.go ma3217/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3217/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3217/raw/engine.blob ]] || [[ "$(git hash-object ma3217/src/zeros3.go)" != "$(cat ma3217/raw/engine.blob)" ]];then
 cp ma3217/tmp/unstamped.go ma3217/src/zeros3.go
 rm -f ma3217/raw/stamp.log.stamp.sha256
 (cd ma3217/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3217/src/zeros3.go >ma3217/raw/engine.blob
fi
old=ma3217/sealed-df9596-qualified-audit-portfolio.patch
back=ma3217/reverse-df9596-qualified-audit-portfolio.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3217/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3217/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3217/raw/reapply.log
cmp "$tmp/zeros3.go" ma3217/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3217/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3217 exact forward and inverse\n' >>ma3217/raw/reapply.log
sha256sum -c lr868/archive-inputs.sha256
export MA3184_ROOT="$r"
cd ma3217/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go zeros3_fb02_fuzz_test.go ../../lr868/archive-inputs.sha256 testdata/fb11/{zero-change.json,snapshot-index.hex});$GOMAXPROCS"
targets='^(TestMA(2410|2411|3186|3187|3192|3195|3209).*|TestListParts_Pagination_(RestartThenPaginate|OverwrittenPartNoDuplicate)|TestListMultipartUploads_Pagination_(CommonPrefixBoundary|SameKeyMultipleUploadIDs_PageSplit)|TestMultipart_Concurrency_DifferentPartNumbersAllSurvive|TestFB13CASReach.*|TestAuthority.*(Copy|Restore|GC).*|TestFB02_SnapshotSession.*|TestFB11Snapshot.*Golden|TestDF24PlanCache(Exact|ApplyEquivalent|Restart)|TestDF45ProducerIdentity|FuzzFB02SnapshotIndex)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=620s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=640s
proof='MA3203 exact compact index proof|MA3186 exact native keys=29126|MA3192 exact signed replies=48|MA3195 exact independently decoded payloads=288|MA3187 exact portable frame and signed responses=7'
for p in focus race;do
 test "$(grep -Ec "$proof" "../raw/$p.log")" = 6
 test "$(grep -c 'MA3209 exact point copy and restore with size refusal layout=' "../raw/$p.log")" = 2
 for name in TestMA2410PartPagePreservesOrder TestMA2411ExactCursorFilter;do grep -q "^--- PASS: $name" "../raw/$p.log";done
done
grep -h -E "$proof" ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
