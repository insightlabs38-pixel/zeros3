#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
test "$(cat ma3185/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3187/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2800000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3187/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3187/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do
 ln -sfn "$r/ma3121/upstream/$n" "ma3187/src/$n"
done
mkdir -p ma3187/src/testdata/fb11
for item in zero-change.json snapshot-index.hex;do
    ln -sfn "$r/ma3062/src/testdata/fb11/$item" "ma3187/src/testdata/fb11/$item"
done
test "$(git hash-object ma3187/src/testdata/fb11/zero-change.json)" = c27a7ea01bfdfbf0a94a3eda50bb81bed2a4571f
test "$(git hash-object ma3187/src/testdata/fb11/snapshot-index.hex)" = 197430559abffa4ace07084d7336e7144c4f5a41
cp ma3187/native_test.go ma3187/src/audit_snapshot_digest_test.go
test ! -L ma3187/src/zeros3.go
python3 ma3187/generate.py "$owner" ma2503/df84-85-snapshot-stream-identity.patch ma3187/tmp/unstamped.go
gofmt -w ma3187/tmp/unstamped.go ma3187/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3187/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3187/raw/engine.blob ]] || [[ "$(git hash-object ma3187/src/zeros3.go)" != "$(cat ma3187/raw/engine.blob)" ]];then
 cp ma3187/tmp/unstamped.go ma3187/src/zeros3.go
 rm -f ma3187/raw/stamp.log.stamp.sha256
 (cd ma3187/src;python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3187/src/zeros3.go >ma3187/raw/engine.blob
fi
patchfile=ma3187/sealed-df9596-snapshot-open-portable-digest.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3187/src/zeros3.go || [[ $? == 1 ]]) >"$patchfile"
cp "$owner" "$tmp/zeros3.go";patch --batch --fuzz=0 "$tmp/zeros3.go" <"$patchfile" >ma3187/raw/reapply.log
cmp "$tmp/zeros3.go" ma3187/src/zeros3.go
cd ma3187/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go testdata/fb11/{zero-change.json,snapshot-index.hex});$GOMAXPROCS"
targets='^(TestMA3187.*|TestFB02_SnapshotSession.*|TestFB11.*Snapshot.*|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=900s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=1100s
proof='MA3187 exact portable frame and signed responses=7|^--- PASS: TestFB02_SnapshotSessionCorruptDescriptor'
for p in focus race;do test "$(grep -Ec "$proof" "../raw/$p.log")" = 3;done
grep -h -E "$proof" ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
