#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5510/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CAIDA_DIR5485=/tmp/zs-caida5484/windows ZS_CAIDA_WINDOWS5485="$r/studies/5484/out/windows.json"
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
if [[ ! -e /tmp/zs-caida5484/as-caida.tar.gz ]];then
 mkdir -p /tmp/zs-caida5484
 tmp=$(mktemp /tmp/zs-caida5484/snap.XXXXXX)
 curl -fLsS --retry 2 --max-time 180 https://snap.stanford.edu/data/as-caida.tar.gz -o "$tmp"
 printf '6e06d0f4345d9e7f30bbe44bad9f67424abb956f8324bc2ce99c76a852f6c116  %s\n' "$tmp"|sha256sum -c -
 mv -n "$tmp" /tmp/zs-caida5484/as-caida.tar.gz
fi
sha256sum -c "$out/fixture.sha256"
python studies/5485/produce.py >"$out/producer-replay.txt" 2>&1
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/topology5510.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go studies/5510/reference_test.go "$build/"
patch -s "$build/zeros3.go" studies/5510/patch.diff
test "$(git hash-object "$build/zeros3.go")" = "$(cat "$out/candidate.git")"
test "$(sha256sum "$build/zeros3.go"|cut -d' ' -f1)" = "$(cat "$out/candidate.sha256")"
set +e;(cd "$build";GOGC=90 go test -v -run '^TestNativeGraphTopology5510$' -timeout=20m zeros3.go reference_test.go) >"$out/candidate.txt" 2>&1
rc=$?;set -e;test "$rc" = 0 || { echo "$rc" >"$out/native-reference.exit";exit "$rc"; }
set +e;(cd "$build";GOGC=80 go test -race -v -run '^TestNativeGraphTopology5510$' -timeout=20m zeros3.go reference_test.go) >"$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/race.exit";test "$rc" = 0 || { echo "$rc" >"$out/native-reference.exit";exit "$rc"; }
cp owner263/zeros3.go "$build/zeros3.go";python studies/5510/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = "$(cat "$out/candidate.git")"
test "$(sha256sum "$build/zeros3.go"|cut -d' ' -f1)" = "$(cat "$out/candidate.sha256")"
printf 'exact replay engine %s\n' "$(cat "$out/candidate.git")" >"$out/replay.txt"
cat "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
