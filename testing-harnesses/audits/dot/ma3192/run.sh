#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3192/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3189/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3192/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3121/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3192/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3192/src/$n";done
ln -sfn "$r/ma3187/src/testdata" ma3192/src/
test ! -L ma3192/src/zeros3.go
python3 ma3192/generate.py "$owner" ma3192/tmp/unstamped.go
python3 ma3192/build-test.py ma3188/native_test.go ma3192/test-body.in ma3192/src/audit_snapshot_share_test.go
gofmt -w ma3192/tmp/unstamped.go ma3192/src/audit_snapshot_share_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3192/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3192/raw/engine.blob ]] || [[ "$(git hash-object ma3192/src/zeros3.go)" != "$(cat ma3192/raw/engine.blob)" ]];then
 cp ma3192/tmp/unstamped.go ma3192/src/zeros3.go
 rm -f ma3192/raw/stamp.log.stamp.sha256
 (cd ma3192/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3192/src/zeros3.go >ma3192/raw/engine.blob
fi
old=ma3192/sealed-df9596-paged-session-index-reproof.patch
back=ma3192/reverse-df9596-paged-session-index-reproof.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3192/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3192/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3192/raw/reapply.log
cmp "$tmp/zeros3.go" ma3192/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3192/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3192 exact forward and inverse\n' >>ma3192/raw/reapply.log
sha256sum -c lr868/archive-inputs.sha256
export MA3192_ROOT="$r"
cd ma3192/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_snapshot_share_test.go ../../lr868/archive-inputs.sha256 testdata/fb11/{zero-change.json,snapshot-index.hex});$GOMAXPROCS"
targets='^(TestMA3192.*|TestFB02_SnapshotSession.*|TestFB11Snapshot.*Golden|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=650s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=650s
proof='MA3192 exact signed replies=48|MA3192 small and legacy use stock'
for p in focus race;do test "$(grep -Ec "$proof" "../raw/$p.log")" = 2;done
grep -h -E "$proof" ../raw/{focus,race}.log >../raw/byte-proof.txt
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
