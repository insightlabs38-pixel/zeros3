#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5567/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_FLIGHT5565=/tmp/zs-flight5564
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
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p "$ZS_FLIGHT5565"
 for f in airports.dat routes.dat;do curl -fLsS --retry 2 --max-time 90 "https://raw.githubusercontent.com/jpatokal/openflights/e119ba4745095a28765224aeead6c350f6d5f126/data/$f" -o "$ZS_FLIGHT5565/$f";done
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/bounded5565.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go "$build/";cp studies/5565/weighted_test.go studies/5567/random_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5565/native.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = 9ddb29269ea167f9d8750649b6636d774e2398f4
printf 'dffd7fb23b90ef68fbeaa0b3dbfecccf4195dc038d6dc706c54784985118a026  %s\n' "$build/zeros3.go"|sha256sum -c - >>"$out/replay.txt"
echo 0 > "$out/replay.exit"
set +e
(cd "$build";GOGC=90 go test -v -run '^TestDF262BoundedWeightRandom5567$' -timeout=20m zeros3.go weighted_test.go random_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;echo "$rc" > "$out/normal.exit"
if [[ "$rc" == 0 ]];then
 (cd "$build";GOGC=90 go test -race -v -run '^TestDF262BoundedWeight' -timeout=20m zeros3.go weighted_test.go random_test.go) >"$out/native-race.txt" 2>&1
 rc=$?;echo "$rc" > "$out/race.exit"
fi
echo "$rc" >"$out/native-reference.exit";exit "$rc"
