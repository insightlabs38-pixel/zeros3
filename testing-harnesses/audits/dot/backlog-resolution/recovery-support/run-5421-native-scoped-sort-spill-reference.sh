#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5421/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5416="$r" ZS_PYPI5410="$r/fixtures/pypi4979/events.jsonl.gz"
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
build=$(mktemp -d "$TMPDIR/relrescue5410.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner259/zeros3.go studies/5410/reference_test.go studies/5410/codec_test.go studies/5421/holdout_test.go studies/5421/pypi_test.go studies/5421/raw_control_test.go "$build/"
python studies/5410/instrument.py "$build/zeros3.go";python studies/5421/instrument.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = fc07de0d1af8d3ae6770567940217cbc8076f8b5
printf '835160104ac5c9ce921b105ba667f773943575631e5bdc71910df12064dd8326  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e;(cd "$build";GOGC=90 go test -v -run '^Test(ScopedSpillHoldout5421|ScopedSpillPyPI5421|ScopedSpillOtherWriter5421|CompressedSpillControls5410)$' -timeout=20m zeros3.go reference_test.go codec_test.go holdout_test.go pypi_test.go raw_control_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
