#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma3268/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3259 ma3262;do test "$(cat "$stage/run.exit")" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2600000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3268/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
owner="$r/ma3259/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$owner")" = aa73397937384e88f2646b2417ef8ce3327ffb0d
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3268/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3268/src/$n";done
test ! -L ma3268/src/zeros3.go
python3 ma3268/generate.py "$owner" ma3268/tmp/unstamped.go
for n in zeros3_df97_test.go zeros3_df98_test.go;do
 test ! -L "ma3268/src/$n";cp "ma3259/upstream/$n" "ma3268/src/$n"
done
cp ma3268/ma3268_test.go ma3268/src/audit_compact_root_order_test.go
cp ma3238/ma3238_test.go ma3268/src/audit_compact_root_lifecycle_test.go
gofmt -w ma3268/tmp/unstamped.go ma3268/src/audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" ma3268/tmp/unstamped.go);$GOMAXPROCS"
if [[ ! -s ma3268/raw/engine.blob ]] || [[ "$(git hash-object ma3268/src/zeros3.go)" != "$(cat ma3268/raw/engine.blob)" ]];then
 cp ma3268/tmp/unstamped.go ma3268/src/zeros3.go
 rm -f ma3268/raw/stamp.log.stamp.sha256
 (cd ma3268/src; python3 "$map" zeros3.go;run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 git hash-object ma3268/src/zeros3.go >ma3268/raw/engine.blob
fi
old=ma3268/sealed-df9798-compact-multipart-run.patch
back=ma3268/reverse-df9798-compact-multipart-run.patch
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma3268/src/zeros3.go || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go ma3268/src/zeros3.go "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$old" >ma3268/raw/reapply.log
cmp "$tmp/zeros3.go" ma3268/src/zeros3.go
patch --batch --fuzz=0 "$tmp/zeros3.go" <"$back" >>ma3268/raw/reapply.log
cmp "$tmp/zeros3.go" "$owner"
printf 'MA3268 exact forward and inverse\n' >>ma3268/raw/reapply.log
cd ma3268/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
targets='^(TestDF9[78].*|TestMA3268CleanObservedRun|TestMA3238ActualLooseExpiryReclaim|TestDF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=420s
run_phase race ../raw/race.log go test -race -short -v -run "$targets" -count=1 -timeout=470s
for p in focus race;do
 grep -q 'MA3268 exact six observed roots' "../raw/$p.log"
 grep -q 'MA3238 exact physical-before=' "../raw/$p.log"
 test "$(grep -c '^--- PASS: TestDF9[78]' "../raw/$p.log")" = 12
done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
