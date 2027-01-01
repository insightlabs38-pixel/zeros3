#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
out=studies/5264/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5264="$r" ZS_N5_IMAGES5264=/tmp/zs-native-n5-images5264
mkdir -p "$GOCACHE" "$TMPDIR" "$out"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
tool=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin
export PATH="$tool:$PATH"
test "$(go version)" = "go version go1.27.0 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if [[ -d "$ZS_N5_IMAGES5264" ]];then
 ZS_N5_IMAGES5264=$(mktemp -d /tmp/n5-native5264.XXXXXX);rmdir "$ZS_N5_IMAGES5264"
fi
export ZS_N5_IMAGES5264
python studies/5261/restore.py "$ZS_N5_IMAGES5264" >"$out/fixture-restore.json"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "${TMPDIR}/n5-extent-reference.XXXXXX");trap 'rm -rf -- "$build"' EXIT
base="$build/zeros3.go"
curl -fsSL --retry 2 --max-time 90 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/b811b52aa4a26b1c205571c9ff08f15621f937ce/zeros3.go -o "$base"
test "$(git hash-object "$base")" = 1baf52aba7b0f17a40d9b176629462465becff13
printf 'f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69  %s\n' "$base"|sha256sum -c -
(
 cd "$build"
 for n in 2553 2555 2566 2579;do
  patch --fuzz=0 -p1 <"$r/studies/5263/out/parent-$n.patch"
  git hash-object zeros3.go;sha256sum zeros3.go
 done
) >"$out/parent-replay.txt"
cmp studies/5263/out/parent-replay.txt "$out/parent-replay.txt"
test "$(git hash-object "$base")" = 196a3328c36ccce24f2de16fc26b515255b5abe9
cp studies/5264/reference_test.go "$build/"
go version >"$out/go-version.txt"
set +e
(cd "$build"; GOGC=90 go test -v -run '^TestN5ActualNativeExtents5264$' -timeout=15m zeros3.go reference_test.go) >"$out/native-reference.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
