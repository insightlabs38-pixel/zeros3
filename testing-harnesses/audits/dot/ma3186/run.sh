#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
pins=()
if [[ -n "${AUDIT_QUEUE_PINS:-}" ]];then pins=(--pins "$AUDIT_QUEUE_PINS");fi
python3 run-tools/check-stage-receipts.py "$r" "${pins[@]}" ma3181 ma3184
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3186/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3186/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3186/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3186/src/$n"
done
test ! -L ma3186/src/zeros3.go
sha256sum -c lr868/archive-inputs.sha256
cp "$owner" ma3186/tmp/uuid.go
patch --batch --fuzz=0 ma3186/tmp/uuid.go <ma3181/sealed-df9596-compact-snapshot-session-ids.patch >ma3186/raw/uuid-reapply.log
test "$(git hash-object ma3186/tmp/uuid.go)" = a59a7c9129c2d01500f3597124a960ceb0977c9f
fuzzsrc="$r/ma3062/src/zeros3_fb02_fuzz_test.go"
test "$(git hash-object "$fuzzsrc")" = a65959bc9c734652e7fdf3d7b2ddc840274dbbb3
test -L ma3186/src/zeros3_fb02_fuzz_test.go
unlink ma3186/src/zeros3_fb02_fuzz_test.go
cp "$fuzzsrc" ma3186/src/zeros3_fb02_fuzz_test.go
patch --batch --fuzz=0 ma3186/src/zeros3_fb02_fuzz_test.go <ma3181/snapshot-index-fuzz-accessor.patch >ma3186/raw/fuzz-reapply.log
python3 ma3186/generate.py ma3186/tmp/uuid.go ma3186/tmp/unstamped.go
python3 ma3186/generate-test.py ma3184/native_test.go ma3186/test-body.in ma3186/src/audit_snapshot_arena_test.go
gofmt -w ma3186/tmp/unstamped.go ma3186/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3186/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3186/raw/engine.blob ]] || [[ "$(git hash-object ma3186/src/zeros3.go)" != "$(cat ma3186/raw/engine.blob)" ]];then
 cp ma3186/tmp/unstamped.go ma3186/src/zeros3.go
 rm -f ma3186/raw/stamp.log.stamp.sha256
 (cd ma3186/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3186/src/zeros3.go >ma3186/raw/engine.blob
fi
patchfile=ma3186/sealed-df9596-compact-snapshot-index-guard.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3186/src/zeros3.go || [[ $? == 1 ]]) >"$patchfile"
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <"$patchfile" >ma3186/raw/reapply.log
cmp "$tmp/zeros3.go" ma3186/src/zeros3.go
cd ma3186/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go zeros3_fb02_fuzz_test.go);$GOMAXPROCS"
export MA3184_ROOT="$r"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum ../../lr868/archive-inputs.sha256)"
targets='^(TestMA3186.*|TestFB02_SnapshotSession.*|TestDF45ProducerIdentity|FuzzFB02SnapshotIndex)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
proof='MA3186 exact native keys=29126 signed replies=19|MA3186 exact stock fallback keys='
for p in focus race;do test "$(grep -Ec "$proof" "../raw/$p.log")" = 3;done
grep -h -E "$proof" ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
