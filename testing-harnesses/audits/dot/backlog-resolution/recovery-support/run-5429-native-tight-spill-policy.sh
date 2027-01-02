#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5429/out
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
build=$(mktemp -d "$TMPDIR/reltight5429.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5425/common_test.go studies/5429/candidate_controls_test.go "$build/"
patch -s "$build/zeros3.go" studies/5429/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 94ca353a3a740e4a97b14dcbd43912d198eeed43
printf '6a8ae26e6501df8bd3d3163992e76455c2cc43d4c0bc4aac63d4a8bdc494f376  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e
(cd "$build";GOGC=90 go test -v -run '^Test(NativeAutoSortSpill5425|NativeAutoSpillSQL5425|AutoNativeSpillCodec5425|AutoNativeRawWriter5425|LooseSpillPolicy5429)$' -timeout=25m zeros3.go common_test.go candidate_controls_test.go) >"$out/candidate.txt" 2>&1
b=$?
set -e
test "$b" = 0 || { echo "$b" >"$out/native-reference.exit";exit "$b"; }
python studies/5429/compare.py studies/5425/out/baseline.txt "$out/candidate.txt" >"$out/comparison.json"
set +e
(cd "$build";GOGC=80 ZS_RACE5425=1 go test -race -v -run '^Test(NativeAutoSortSpill5425|AutoNativeSpillCodec5425|AutoNativeRawWriter5425|LooseSpillPolicy5429)$' -timeout=20m zeros3.go common_test.go candidate_controls_test.go) >"$out/race.txt" 2>&1
c=$?
set -e
echo "$c" >"$out/race.exit";test "$c" = 0 || { echo "$c" >"$out/native-reference.exit";exit "$c"; }
cp owner259/zeros3.go "$build/zeros3.go";python studies/5429/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 94ca353a3a740e4a97b14dcbd43912d198eeed43
printf 'replay exact engine 94ca353a3a740e4a97b14dcbd43912d198eeed43\n' >"$out/replay.txt"
cat "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
