#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat ma3179/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3181/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3181/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3181/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3181/src/$n"
done
cp ma3181/native_test.go ma3181/src/audit_snapshot_ids_test.go
test ! -L ma3181/src/zeros3.go
fuzzsrc="$r/ma3062/src/zeros3_fb02_fuzz_test.go"
test "$(git hash-object "$fuzzsrc")" = a65959bc9c734652e7fdf3d7b2ddc840274dbbb3
test -L ma3181/src/zeros3_fb02_fuzz_test.go
unlink ma3181/src/zeros3_fb02_fuzz_test.go
python3 ma3181/generate.py "$owner" ma3181/tmp/unstamped.go "$fuzzsrc" ma3181/src/zeros3_fb02_fuzz_test.go
gofmt -w ma3181/tmp/unstamped.go ma3181/src/{audit_snapshot_ids_test.go,zeros3_fb02_fuzz_test.go}
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3181/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3181/raw/engine.blob ]] || [[ "$(git hash-object ma3181/src/zeros3.go)" != "$(cat ma3181/raw/engine.blob)" ]];then
 cp ma3181/tmp/unstamped.go ma3181/src/zeros3.go
 rm -f ma3181/raw/stamp.log.stamp.sha256
 (cd ma3181/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3181/src/zeros3.go >ma3181/raw/engine.blob
fi
patchfile=ma3181/sealed-df9596-compact-snapshot-session-ids.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3181/src/zeros3.go || [[ $? == 1 ]]) >"$patchfile"
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <"$patchfile" >ma3181/raw/reapply.log
cmp "$tmp/zeros3.go" ma3181/src/zeros3.go
cd ma3181/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go zeros3_fb02_fuzz_test.go);$GOMAXPROCS"
targets='^(TestMA3181ExactManySnapshotIDs|TestFB02_SnapshotSession.*|TestDF45ProducerIdentity|FuzzFB02SnapshotIndex)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
run_phase fuzz ../raw/fuzz.log go test -run '^$' -fuzz '^FuzzFB02SnapshotIndex$' -parallel=2 -fuzztime=10s -timeout=1100s
proof='MA3181 exact signed descriptor comparisons=67|^--- PASS: TestFB02_SnapshotSessionBounds'
for p in focus race;do test "$(grep -Ec "$proof" "../raw/$p.log")" = 3;done
grep -h -E "$proof" ../raw/{focus,race}.log >../raw/byte-proof.txt
addfuzz=../snapshot-index-fuzz-accessor.patch
(diff -u --label a/zeros3_fb02_fuzz_test.go --label b/zeros3_fb02_fuzz_test.go "$fuzzsrc" zeros3_fb02_fuzz_test.go || [[ $? == 1 ]]) >"$addfuzz"
cp "$fuzzsrc" "$tmp/zeros3_fb02_fuzz_test.go"
patch --batch --fuzz=0 "$tmp/zeros3_fb02_fuzz_test.go" <"$addfuzz" >../raw/fuzz-reapply.log
cmp "$tmp/zeros3_fb02_fuzz_test.go" zeros3_fb02_fuzz_test.go
patch --batch --fuzz=0 -R "$tmp/zeros3_fb02_fuzz_test.go" <"$addfuzz" >>../raw/fuzz-reapply.log
cmp "$tmp/zeros3_fb02_fuzz_test.go" "$fuzzsrc"
echo "MA3181 exact companion round trip $(git hash-object "$tmp/zeros3_fb02_fuzz_test.go")" >>../raw/fuzz-reapply.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
