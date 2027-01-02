#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5587/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PA5574=/tmp/zs-road5538/roadNet-PA.txt.gz ZS_GRAPH_LARGE_ROOT="$r/large-temp"
mkdir -p "$GOCACHE" "$TMPDIR" "$out" "$ZS_GRAPH_LARGE_ROOT";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -e owner263/zeros3.go ]];then
 mkdir -p owner263;tmp=$(mktemp owner263/owner.XXXXXX)
 curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/df9687830115e23c66b70d36935ec02c67afbb3a/zeros3.go -o "$tmp"
 test "$(git hash-object "$tmp")" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
 printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  %s\n' "$tmp"|sha256sum -c -
 mv -n "$tmp" owner263/zeros3.go
fi
test "$(git hash-object owner263/zeros3.go)" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  owner263/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-road5538
 for name in PA CA;do if ! test -f "/tmp/zs-road5538/roadNet-$name.txt.gz";then curl -fLsS --retry 2 --max-time 120 "https://snap.stanford.edu/data/roadNet-$name.txt.gz" -o "/tmp/zs-road5538/roadNet-$name.txt.gz";fi;done
fi
sha256sum -c "$out/fixture.sha256"
# Do not risk a full native temporary store when the disk cannot support it.
if test "$(df -B1 --output=avail "$ZS_GRAPH_LARGE_ROOT"|tail -1|tr -d ' ')" -lt 1250000000;then echo 'insufficient local durable scratch for full graph' > "$out/resource-blocked.txt";exit 75;fi
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/adjfull5574.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go "$build/";cp studies/5587/full_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5578/native.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = d4d362be8560a0e4278d67bf763251725009e621
printf 'e17672fbdcf1f72d0d2e204ebedc697ff99bd49efefaf8c6a25519f30946a3d6  %s\n' "$build/zeros3.go"|sha256sum -c - >>"$out/replay.txt"
echo 0 > "$out/replay.exit"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeLoadedLabelsFull5587$' -timeout=24m zeros3.go full_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;echo "$rc" > "$out/native-reference.exit";exit "$rc"
