#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3276/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3259 ma3272;do test "$(cat "$stage/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3276/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3259/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = aa73397937384e88f2646b2417ef8ce3327ffb0d
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3276/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3276/src/$n";done
test ! -L ma3276/src/zeros3.go
python3 ma3276/generate.py "$owner" ma3276/tmp/unstamped.go
test ! -L ma3276/src/zeros3_df97_test.go;cp ma3259/upstream/zeros3_df97_test.go ma3276/src/
cp ma3276/ma3276_test.go ma3276/src/audit_flat_proof_test.go
gofmt -w ma3276/tmp/unstamped.go ma3276/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3276/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3276/raw/engine.blob ]] || [[ "$(git hash-object ma3276/src/zeros3.go)" != "$(cat ma3276/raw/engine.blob)" ]];then
 cp ma3276/tmp/unstamped.go ma3276/src/zeros3.go
 rm -f ma3276/raw/stamp.log.stamp.sha256
 (cd ma3276/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3276/src/zeros3.go >ma3276/raw/engine.blob
fi
old=ma3276/sealed-df9798-flat-proof-schedule.patch
back=ma3276/reverse-df9798-flat-proof-schedule.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3276/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3276/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3276/raw/reapply.log
cmp "$tmp/zeros3.go" ma3276/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3276/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3276 exact forward and inverse\n' >>ma3276/raw/reapply.log
cd ma3276/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3276FlatProofsStillValidate|TestDF97BodiesSharedFramesEqualIncumbent|TestDF97BodyProofOrder|TestDF97FramePool|TestDF87BodiesEqualIncumbent|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=420s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=470s
for p in focus race;do
 test "$(grep -c '^--- PASS: Test' "../raw/$p.log")" = 6
 test "$(grep -c 'MA3276 exact flat' "../raw/$p.log")" = 3
done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
