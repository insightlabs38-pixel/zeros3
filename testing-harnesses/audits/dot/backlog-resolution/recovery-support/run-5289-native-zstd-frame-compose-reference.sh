#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5289/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5289="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner251/zeros3.go ]];then mkdir -p owner251;curl -fsSL --retry 2 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/7498f738db0ae013e84d3e32864b54b44660912d/zeros3.go -o owner251/zeros3.go;fi
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
tool=/tmp/zs-go1275
if [[ ! -x "$tool/go/bin/go" ]];then
 mkdir -p "$tool";z=$(mktemp /tmp/go1275.XXXXXX.tar.gz);trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336;tar -xzf "$z" -C "$tool";rm -f "$z";trap - EXIT
fi
export PATH="$tool/go/bin:$PATH";test "$(go version)" = "go version go1.27.5 linux/amd64";sha256sum -c "$out/inputs-preflight.sha256"
bash studies/5289/build-tools.sh >"$out/official-build.txt" 2>&1
if ! python -c 'import zstandard;assert zstandard.__version__=="0.25.0"';then python -m pip install --no-cache-dir --target /tmp/zs-zstd5289-py zstandard==0.25.0;export PYTHONPATH="/tmp/zs-zstd5289-py${PYTHONPATH:+:$PYTHONPATH}";fi
build=$(mktemp -d "$TMPDIR/seek-compose5289.XXXXXX");trap 'rm -rf -- "$build"' EXIT
export ZS_ENCODED5289="$build/encoded" ZS_OUTPUT5289="$build/output";mkdir "$ZS_OUTPUT5289"
python studies/5288/source.py "$build/sources" >"$out/source-restore.json";python studies/5289/plan.py "$ZS_ENCODED5289" "$build/sources" >"$out/plan-replay.json";cmp "$out/plan.json" "$out/plan-replay.json"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
cp owner251/zeros3.go studies/5289/reference_test.go "$build/"
go version >"$out/go-version.txt";set +e
(cd "$build";GOGC=90 go test -v -run '^TestZstdSeekableComposeActual5289$' -timeout=15m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-stage.exit";if [[ "$rc" != 0 ]];then echo "$rc" >"$out/native-reference.exit";exit "$rc";fi
cp "$ZS_OUTPUT5289/native.json" "$out/native.json"
set +e
python studies/5289/verify.py "$ZS_OUTPUT5289" "$build/sources" >"$out/external.json" 2>"$out/external-error.txt"
rc=$?;set -e;echo "$rc" >"$out/external.exit";echo "$rc" >"$out/native-reference.exit";exit "$rc"
