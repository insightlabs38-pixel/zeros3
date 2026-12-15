#!/bin/bash
# Optional clean patch gate on the attested DF103 owner.
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
stage="${1:?stage}"; slug="${2:?patch slug}"; targets="${3:?test selection}"
expected="${4:?test groups}"; exact="${5:?new signed or exact receipts}"
[[ "$stage" =~ ^ma[0-9]+$ && "$slug" =~ ^[a-z0-9-]+$ && "$expected" =~ ^[0-9]+$ && "$exact" =~ ^[0-9]+$ ]]
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f "$stage/run.exit" || exit 0
. ./run-tools/run_phase.sh
. ./run-tools/run-stamp-guard.sh
test "$(cat ma3335/run.exit)" = 0
owner="$r/ma3335/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/ma3335/tmp/producer-updater"
test "$(git hash-object "$owner")" = cb73ae26516bdb211defa9fbf6a6aaee7f7b907b
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
mkdir -p "$stage"/{tmp,src,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/$stage/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=78 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
if [[ ! -x "$updater" ]];then
    mkdir -p "$(dirname "$updater")"
    (cd "$r/ma3335/upstream"; go test -c -o "$updater")
    "$updater" -test.list '^TestDF45ProducerIdentity$' | grep -qx TestDF45ProducerIdentity
fi
for f in "$r"/ma3335/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "$stage/src/";done
test ! -L "$stage/src/zeros3.go"
python3 "$stage/generate.py" "$owner" "$stage/tmp/unstamped.go"
test -f "$stage/${stage}_test.go"
cp "$stage/${stage}_test.go" "$stage/src/audit_clean_current_test.go"
gofmt -w "$stage/tmp/unstamped.go" "$stage/src/audit_clean_current_test.go"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$stage/tmp/unstamped.go");$GOMAXPROCS"
(cd "$stage/src"; run_stamp_guard ../tmp/unstamped.go zeros3.go ../raw/stamp.log ../raw/engine.blob bash -ec 'python3 "$1" zeros3.go; exec env ZEROS3_PRODUCER_UPDATE=1 "$2" -test.v -test.run "^TestDF45ProducerIdentity$" -test.count=1 -test.timeout=220s' bash "$map" "$updater")
old="$stage/sealed-df103-$slug.patch"
back="$stage/reverse-df103-$slug.patch"
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" "$stage/src/zeros3.go" || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go "$stage/src/zeros3.go" "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 --quiet "$tmp/zeros3.go" <"$old"
cmp "$tmp/zeros3.go" "$stage/src/zeros3.go"
patch --batch --fuzz=0 --quiet "$tmp/zeros3.go" <"$back"
cmp "$tmp/zeros3.go" "$owner"
printf '%s exact forward and inverse\n' "$stage" >"$stage/raw/reapply.log"
cd "$stage/src"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3335/owner-root.json zeros3.go audit_clean_current_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=320s
run_phase race ../raw/race.log go test -short -race -v -run "$targets" -count=1 -timeout=380s
for p in focus race;do
 test "$(grep -c '^--- PASS: Test' "../raw/$p.log")" = "$expected"
 test "$(grep -ci -- "${AUDIT_RECEIPT_PATTERN:-$stage exact}" "../raw/$p.log")" = "$exact"
done
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
