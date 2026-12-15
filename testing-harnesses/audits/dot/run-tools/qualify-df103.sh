#!/bin/bash
# Optional clean patch gate on an explicitly attested immutable owner.
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
stage="${1:?stage}"; slug="${2:?patch slug}"; targets="${3:?test selection}"
expected="${4:?test groups}"; exact="${5:?new signed or exact receipts}"
race_targets="${AUDIT_RACE_TARGETS:-$targets}"
race_expected="${AUDIT_EXPECT_RACE_GROUPS:-$expected}"
[[ "$stage" =~ ^ma[0-9]+$ && "$slug" =~ ^[a-z0-9-]+$ && "$expected" =~ ^[0-9]+$ && "$race_expected" =~ ^[0-9]+$ && "$exact" =~ ^[0-9]+$ ]]
# A caller that narrows race must declare its exact group count.
if [[ "$race_targets" != "$targets" ]];then
    test -n "${AUDIT_EXPECT_RACE_GROUPS:-}"
fi
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f "$stage/run.exit" || exit 0
. ./run-tools/run_phase.sh
. ./run-tools/run-stamp-guard.sh
case "${AUDIT_PINNED_OWNER:-df103}" in
    df103) base=ma3335; label=df103; engine=cb73ae26516bdb211defa9fbf6a6aaee7f7b907b;;
    df104-105) base=ma3382; label=df104-105; engine=379e2843c58b26c3a97af3799f458a923bb302ab;;
    df106-107) base=ma3662; label=df106-107; engine=eef6ce19277b07e3c3f2ecfdd416d5a4ce0cad5d;;
    df108-109) base=ma3782; label=df108-109; engine=e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47;;
    *) echo "unsupported owner" >&2; exit 2;;
esac
test "$(cat "$base/run.exit")" = 0
owner="$r/$base/upstream/zeros3.go"
map="$r/ma2510/tmp/srcmap.py";updater="$r/$base/tmp/producer-updater"
test "$(git hash-object "$owner")" = "$engine"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
mkdir -p "$stage"/{tmp,src,raw}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/$stage/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=78 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
if [[ ! -x "$updater" ]];then
    mkdir -p "$(dirname "$updater")"
    (cd "$r/$base/upstream"; go test -c -o "$updater")
    "$updater" -test.list '^TestDF45ProducerIdentity$' | grep -qx TestDF45ProducerIdentity
fi
for f in "$r/$base"/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" "$stage/src/";done
test ! -L "$stage/src/zeros3.go"
python3 "$stage/generate.py" "$owner" "$stage/tmp/unstamped.go"
test -f "$stage/${stage}_test.go"
cp "$stage/${stage}_test.go" "$stage/src/audit_clean_current_test.go"
gofmt -w "$stage/tmp/unstamped.go" "$stage/src/audit_clean_current_test.go"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$stage/tmp/unstamped.go");$GOMAXPROCS"
(cd "$stage/src"; run_stamp_guard ../tmp/unstamped.go zeros3.go ../raw/stamp.log ../raw/engine.blob bash -ec 'python3 "$1" zeros3.go; exec env ZEROS3_PRODUCER_UPDATE=1 "$2" -test.v -test.run "^TestDF45ProducerIdentity$" -test.count=1 -test.timeout=220s' bash "$map" "$updater")
old="$stage/sealed-$label-$slug.patch"
back="$stage/reverse-$label-$slug.patch"
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" "$stage/src/zeros3.go" || [[ $? == 1 ]]) >"$old"
(diff -u --label a/zeros3.go --label b/zeros3.go "$stage/src/zeros3.go" "$owner" || [[ $? == 1 ]]) >"$back"
cp "$owner" "$tmp/zeros3.go"
patch --batch --fuzz=0 --quiet "$tmp/zeros3.go" <"$old"
cmp "$tmp/zeros3.go" "$stage/src/zeros3.go"
patch --batch --fuzz=0 --quiet "$tmp/zeros3.go" <"$back"
cmp "$tmp/zeros3.go" "$owner"
printf '%s exact forward and inverse\n' "$stage" >"$stage/raw/reapply.log"
cd "$stage/src"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../$base/owner-root.json zeros3.go audit_clean_current_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=320s
run_phase race ../raw/race.log go test -short -race -v -run "$race_targets" -count=1 -timeout=380s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = "$expected"
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = "$race_expected"
for p in focus race;do
 test "$(grep -ci -- "${AUDIT_RECEIPT_PATTERN:-$stage exact}" "../raw/$p.log")" = "$exact"
done
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
