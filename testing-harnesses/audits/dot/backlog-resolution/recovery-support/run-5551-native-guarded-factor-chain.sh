#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5551/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_PYPI5551="$r/fixtures/pypi4979/events.jsonl.gz"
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
build=$(mktemp -d "$TMPDIR/chain5551.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go studies/5551/reference_test.go "$build/"
patch -s "$build/zeros3.go" studies/5498/patch.diff
test "$(git hash-object "$build/zeros3.go")" = ef10354b3aca43b9e118eae6f9dd149aa356b667
printf 'cc82f0d85d067745eb7b0478187cb5d1299c03940e52d289a98308b50dc37810  %s\n' "$build/zeros3.go"|sha256sum -c -
patch -s "$build/zeros3.go" studies/5523/patch.diff
test "$(git hash-object "$build/zeros3.go")" = 1440486a82d7b904daf4133fe5f199bd9e0a25cc
patch -s "$build/zeros3.go" studies/5542/patch.diff
test "$(git hash-object "$build/zeros3.go")" = cf164eac7dd9b59eebddcfded1e7661d55f741e2
patch -s "$build/zeros3.go" studies/5551/patch.diff
test "$(git hash-object "$build/zeros3.go")" = "$(cat "$out/candidate.git")"
test "$(sha256sum "$build/zeros3.go"|cut -d' ' -f1)" = "$(cat "$out/candidate.sha256")"
set +e;(cd "$build";GOGC=90 go test -v -run '^TestNative(GuardedAggregate|FGWide)5551$' -timeout=20m zeros3.go reference_test.go) >"$out/candidate.txt" 2>&1
rc=$?;set -e;test "$rc" = 0 || { echo "$rc" >"$out/native-reference.exit";exit "$rc"; }
set +e;(cd "$build";GOGC=80 go test -race -v -run '^TestNative(GuardedAggregate|FGWide)5551$' -timeout=20m zeros3.go reference_test.go) >"$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/race.exit";test "$rc" = 0 || { echo "$rc" >"$out/native-reference.exit";exit "$rc"; }
cp owner263/zeros3.go "$build/zeros3.go";python studies/5498/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = ef10354b3aca43b9e118eae6f9dd149aa356b667
python studies/5523/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = 1440486a82d7b904daf4133fe5f199bd9e0a25cc
python studies/5542/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = cf164eac7dd9b59eebddcfded1e7661d55f741e2
python studies/5551/patch.py "$build/zeros3.go";gofmt -w "$build/zeros3.go"
test "$(git hash-object "$build/zeros3.go")" = "$(cat "$out/candidate.git")"
test "$(sha256sum "$build/zeros3.go"|cut -d' ' -f1)" = "$(cat "$out/candidate.sha256")"
printf 'replay exact engine %s\n' "$(cat "$out/candidate.git")" >"$out/replay.txt"
cat "$out/candidate.txt" "$out/race.txt" >"$out/native-stage.txt"
echo 0 >"$out/native-reference.exit"
