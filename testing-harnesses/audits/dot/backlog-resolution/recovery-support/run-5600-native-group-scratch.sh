#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5600/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5600="$r/fixtures/pypi4979/events.jsonl.gz"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -e owner263/zeros3.go ]];then
 mkdir -p owner263
 tmp=$(mktemp owner263/owner.XXXXXX)
 curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/df9687830115e23c66b70d36935ec02c67afbb3a/zeros3.go -o "$tmp"
 test "$(git hash-object "$tmp")" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
 printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  %s\n' "$tmp"|sha256sum -c -
 mv -n "$tmp" owner263/zeros3.go
fi
test "$(git hash-object owner263/zeros3.go)" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  owner263/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/journal5600.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go studies/5600/journal_test.go studies/5600/stock_test.go "$build/"

patch --batch --fuzz=0 -p1 -d "$build" < studies/5600/native.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = 98b32b8e6d83ae53dfc44bd0cd2aaf220fc2ecbe
printf '2428f2e492cded9eab85f4e7c7217ddac134b830ba55492cd0df2e3cac42e058  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt"
echo 0 >"$out/replay.exit"
set +e
(cd "$build";GOGC=90 go test -v -run '^Test(JournalGrowth|NativeJournalOpen)5600$' -timeout=20m zeros3.go journal_test.go stock_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;echo "$rc" >"$out/normal.exit"
if [[ "$rc" == 0 ]];then
 (cd "$build";GOGC=90 go test -race -v -run '^Test(JournalGrowth|NativeJournalOpen)5600$' -timeout=20m zeros3.go journal_test.go stock_test.go) >"$out/native-race.txt" 2>&1
 rc=$?;echo "$rc" >"$out/race.exit"
fi
echo "$rc" >"$out/native-reference.exit";exit "$rc"
