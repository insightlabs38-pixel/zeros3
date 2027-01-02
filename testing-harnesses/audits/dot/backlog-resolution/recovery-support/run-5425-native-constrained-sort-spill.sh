#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5425/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5425="$r" ZS_PYPI5425="$r/fixtures/pypi4979/events.jsonl.gz"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
test "$(git hash-object owner259/zeros3.go)" = d73fae9053e9de0fa35dbe0f09625b228c1411e1
printf '1fa7a834dc1f0efcc67ce6dafde2d5472fd407f0e95d89e05fd421b46f013f49  owner259/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
bash studies/5397/acquire.sh
p=$(mktemp);cp studies/5416/out/manifest.json "$p";python studies/5416/produce.py;cmp "$p" studies/5416/out/manifest.json;rm -f "$p"
printf 'f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4  fixtures/pypi4979/events.jsonl.gz\n'|sha256sum -c -
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/relproduction5425.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5425/common_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeAuto(SortSpill|SpillSQL)5425$' -timeout=25m zeros3.go common_test.go) >"$out/baseline.txt" 2>&1
a=$?
set -e
test "$a" = 0 || { echo "$a" >"$out/native-reference.exit";exit "$a"; }
patch -s "$build/zeros3.go" studies/5425/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 290d7cb3f0544e8d84fdf2f84ac445ec2369af2b
printf '205255f4d2dd95fb14b9342ba9f5be4f7d3b60e85ba930f9adf69a36830c52e7  %s\n' "$build/zeros3.go"|sha256sum -c -
cp studies/5425/candidate_controls_test.go "$build/"
set +e
(cd "$build";GOGC=90 go test -v -run '^Test(NativeAutoSortSpill|NativeAutoSpillSQL|AutoNativeSpillCodec|AutoNativeRawWriter)5425$' -timeout=25m zeros3.go common_test.go candidate_controls_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
set +e
(cd "$build";GOGC=80 ZS_RACE5425=1 go test -race -v -run '^Test(NativeAutoSortSpill|AutoNativeSpillCodec|AutoNativeRawWriter)5425$' -timeout=20m zeros3.go common_test.go candidate_controls_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit";test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5425/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 290d7cb3f0544e8d84fdf2f84ac445ec2369af2b
printf 'replay exact engine 290d7cb3f0544e8d84fdf2f84ac445ec2369af2b\n' >"$out/replay.txt"
cat "$out/baseline.txt" "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
