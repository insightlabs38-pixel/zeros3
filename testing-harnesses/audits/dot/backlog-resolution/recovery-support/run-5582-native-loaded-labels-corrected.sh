#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5582/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_FLIGHT5565=/tmp/zs-flight5564 ZS_ROAD5556=/tmp/zs-road5543
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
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
if ! sha256sum -c "$out/fixture.flight.sha256";then
 mkdir -p "$ZS_FLIGHT5565"
 for f in airports.dat routes.dat;do curl -fLsS --retry 2 --max-time 90 "https://raw.githubusercontent.com/jpatokal/openflights/e119ba4745095a28765224aeead6c350f6d5f126/data/$f" -o "$ZS_FLIGHT5565/$f";done
fi
sha256sum -c "$out/fixture.flight.sha256"
if ! sha256sum -c "$out/fixture.road.sha256";then
 mkdir -p /tmp/zs-road5538 /tmp/zs-road5543
 for name in PA CA;do if ! test -f "/tmp/zs-road5538/roadNet-$name.txt.gz";then curl -fLsS --retry 2 --max-time 120 "https://snap.stanford.edu/data/roadNet-$name.txt.gz" -o "/tmp/zs-road5538/roadNet-$name.txt.gz";fi;done
 sha256sum -c studies/5538/out/fixture.sha256
 go build -o /tmp/zs-subset5543 studies/5543/subset.go
 /tmp/zs-subset5543 /tmp/zs-road5543 /tmp/zs-road5538/roadNet-PA.txt.gz /tmp/zs-road5538/roadNet-CA.txt.gz
fi
sha256sum -c "$out/fixture.road.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/bounded5565.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go "$build/";cp studies/5565/weighted_test.go studies/5582/labels_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5578/native.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = d4d362be8560a0e4278d67bf763251725009e621
printf 'e17672fbdcf1f72d0d2e204ebedc697ff99bd49efefaf8c6a25519f30946a3d6  %s\n' "$build/zeros3.go"|sha256sum -c - >>"$out/replay.txt"
echo 0 > "$out/replay.exit"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestNativeLoadedLabel(sGraph|Index)5578$' -timeout=20m zeros3.go weighted_test.go labels_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;echo "$rc" > "$out/normal.exit"
if [[ "$rc" == 0 ]];then
 (cd "$build";GOGC=90 go test -race -v -run '^TestNativeLoadedLabel(sGraph|Index)5578$' -timeout=20m zeros3.go weighted_test.go labels_test.go) >"$out/native-race.txt" 2>&1
 rc=$?;echo "$rc" > "$out/race.exit"
fi
echo "$rc" >"$out/native-reference.exit";exit "$rc"
