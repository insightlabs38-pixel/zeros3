#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5658/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_ROUTE5658=/tmp/zs-flight5564/routes.dat
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner267/zeros3.go ]];then mkdir -p owner267;curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/cd62e7e792a79ee058d6b00142d87c5ba508c3fa/zeros3.go -o owner267/zeros3.go;fi
test "$(git hash-object owner267/zeros3.go)" = 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722
printf 'cfab7ef914e208323a4cd56882931d2ed6ab5d5b791541dadcc6187ce18adfed  owner267/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then mkdir -p /tmp/zs-flight5564;curl -fLsS --retry 2 --max-time 90 https://raw.githubusercontent.com/jpatokal/openflights/e119ba4745095a28765224aeead6c350f6d5f126/data/routes.dat -o "$ZS_ROUTE5658";fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/rare5658.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner267/zeros3.go "$build/zeros3.go";cp studies/5658/{actual_test.go,moments_test.go} "$build/"
set +e;(cd "$build";go test -v -run '^TestRareTypePlan5658$' -timeout 15m zeros3.go actual_test.go) > "$out/stock.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/stock.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
patch --batch --fuzz=0 -p1 -d "$build" < studies/5658/candidate.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = a99da07ab416a1be2ba30c451b9ce92ba04557e7
printf '1860e72a74a29c91031b5bd8b6f3fee29535ba010fdf21571696906cfc98a881  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt";echo 0 > "$out/replay.exit"
set +e;(cd "$build";go test -v -run '^Test(RareTypePlan|GraphTypeMoments)5658$' -timeout 15m zeros3.go actual_test.go moments_test.go) > "$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/normal.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
set +e;(cd "$build";go test -race -v -run '^TestGraphTypeMoments5658$' -timeout 20m zeros3.go actual_test.go moments_test.go) > "$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/race.exit";echo "$rc" > "$out/native-reference.exit";exit "$rc"
