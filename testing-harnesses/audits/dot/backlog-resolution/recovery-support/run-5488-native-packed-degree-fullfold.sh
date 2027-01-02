#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5488/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_EPINIONS5483=/tmp/zs-graph5483/soc-Epinions1.txt.gz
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
if [[ ! -e "$ZS_EPINIONS5483" ]];then
 mkdir -p "$(dirname "$ZS_EPINIONS5483")"
 tmp=$(mktemp "$(dirname "$ZS_EPINIONS5483")/snap.XXXXXX")
 curl -fLsS --retry 2 --max-time 120 https://snap.stanford.edu/data/soc-Epinions1.txt.gz -o "$tmp"
 printf '69a2dab71fa5e3a0715487599fc16ca17ddc847379325a6c765bbad6e3e36938  %s\n' "$tmp"|sha256sum -c -
 mv -n "$tmp" "$ZS_EPINIONS5483"
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/fullfold5488.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go studies/5488/reference_test.go "$build/"
patch -s "$build/zeros3.go" studies/5483/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 1c5750ef17c6b4b8bb4ec1314299f9b415769b5a
printf '3480732d4c94644353a1e824123de41af013b72a194017bf1b114521e51d0c05  %s\n' "$build/zeros3.go"|sha256sum -c -
set +e;(cd "$build";GOGC=90 go test -v -run '^TestNativeAdjPackedDegree5488$' -timeout=20m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
