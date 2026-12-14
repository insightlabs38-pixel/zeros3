#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3288/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3259 ma3284 ma3286;do test "$(cat "$stage/run.exit")" = 0;done
for p in focus race;do
  n="$(grep -c 'MA3286 paired round=' "ma3286/raw/$p.log")"
  if [[ "$n" == 60 ]];then
    test "$(grep -c 'MA3286 paired round=' "ma3286/raw/unique-$p.log")" = 30
  else
    test "$n" = 90
  fi
done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3288/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3259/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = aa73397937384e88f2646b2417ef8ce3327ffb0d
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3288/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3288/src/$n";done
test ! -L ma3288/src/zeros3.go
python3 ma3288/generate.py "$owner" ma3288/tmp/unstamped.go
test ! -L ma3288/src/zeros3_df97_test.go;cp ma3259/upstream/zeros3_df97_test.go ma3288/src/
cp ma3259/upstream/zeros3_df98_test.go ma3288/src/
python3 ma3288/build-test.py ma3284/ma3284_test.go ma3275/ma3275_test.go ma3288/src/audit_signed_fixture_test.go ma3288/src/audit_standalone_remote_test.go
gofmt -w ma3288/tmp/unstamped.go ma3288/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3288/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3288/raw/engine.blob ]] || [[ "$(git hash-object ma3288/src/zeros3.go)" != "$(cat ma3288/raw/engine.blob)" ]];then
 cp ma3288/tmp/unstamped.go ma3288/src/zeros3.go
 rm -f ma3288/raw/stamp.log.stamp.sha256
 (cd ma3288/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3288/src/zeros3.go >ma3288/raw/engine.blob
fi
old=ma3288/sealed-df9798-deferred-span-door.patch
back=ma3288/reverse-df9798-deferred-span-door.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3288/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3288/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3288/raw/reapply.log
cmp "$tmp/zeros3.go" ma3288/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3288/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3288 exact forward and inverse\n' >>ma3288/raw/reapply.log
cd ma3288/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestMA3288StandaloneSignedReplay|TestDF9[78].*|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=420s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=470s
for p in focus race;do
 test "$(grep -c '^--- PASS: Test' "../raw/$p.log")" = 14
 test "$(grep -c 'MA3284 exact scenario=' "../raw/$p.log")" = 9
done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
