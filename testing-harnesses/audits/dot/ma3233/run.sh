#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3233/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma2435 ma3218;do test "$(cat "$stage/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3233/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3233/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3233/src/$n";done
test ! -L ma3233/src/zeros3.go
cp "$owner" ma3233/tmp/unstamped.go
python3 ma2430/generate.py ma3233/tmp/unstamped.go --clean
cp ma2435/ma2435_test.go ma3233/src/audit_old_direct_wire_test.go
cp ma3218/ma3218_test.go ma3233/src/audit_durable_roster_test.go
cp ma3233/ma3233_test.go ma3233/src/audit_current_direct_render_test.go
python3 ma2410/generate-test.py "$owner" ma2407/ma2407_test.go ma3233/src/audit_multipart_part_oracle_test.go
gofmt -w ma3233/tmp/unstamped.go ma3233/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3233/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3233/raw/engine.blob ]] || [[ "$(git hash-object ma3233/src/zeros3.go)" != "$(cat ma3233/raw/engine.blob)" ]];then
 cp ma3233/tmp/unstamped.go ma3233/src/zeros3.go
 rm -f ma3233/raw/stamp.log.stamp.sha256
 (cd ma3233/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3233/src/zeros3.go >ma3233/raw/engine.blob
fi
old=ma3233/sealed-df9596-direct-multipart-wire.patch
back=ma3233/reverse-df9596-direct-multipart-wire.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3233/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3233/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3233/raw/reapply.log
cmp "$tmp/zeros3.go" ma3233/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3233/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3233 exact forward and inverse\n' >>ma3233/raw/reapply.log
cd ma3233/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA2435SignedMultipartWireBytes|TestMA3218WidePartsReopen|TestDF68ResponseTypesMatchEncodingXML|TestDF45ProducerIdentity|TestListMultipartUploads_(XMLSpecialCharactersAndLongKeys|Pagination_PrefixMarkerPositions|Pagination_CommonPrefixBoundary)|TestMultipart_HappyPath_TwoParts_GetHeadRangeCopy)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=420s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=470s
run_phase render ../raw/render.log go test -run '^$' -bench '^BenchmarkMA3233Render$' -benchmem -count=3 -benchtime=70ms -timeout=270s
for p in focus race;do
 test "$(grep -c 'MA3218 exact wide reopen' "../raw/$p.log")" = 2
 grep -q '^--- PASS: TestMA2435SignedMultipartWireBytes' "../raw/$p.log"
done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
