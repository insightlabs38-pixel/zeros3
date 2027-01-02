#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out="$r/studies/5509/out"
mkdir -p "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -e owner263/zeros3.go ]];then
 mkdir -p owner263
 tmp=$(mktemp owner263/engine.XXXXXX)
 curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/df9687830115e23c66b70d36935ec02c67afbb3a/zeros3.go -o "$tmp"
 test "$(git hash-object "$tmp")" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
 printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  %s\n' "$tmp"|sha256sum -c -
 mv -n "$tmp" owner263/zeros3.go
fi
test "$(git hash-object owner263/zeros3.go)" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  owner263/zeros3.go\n'|sha256sum -c -
sha256sum -c "$out/inputs-preflight.sha256";sha256sum -c "$out/fixture.sha256"
test "$(/tmp/zs-go1275/go/bin/go version)" = 'go version go1.27.5 linux/amd64'
# RC only in a private workspace subdir, cleanup private compiler and caches.
tool=$(mktemp -d /workspace/scratch/59970b1bf780/go128rc5509.XXXXXX)
build=$(mktemp -d /tmp/zs-go5509.XXXXXX)
trap 'rm -rf -- "$tool" "$build"' EXIT
rcArchive=/tmp/zs-go128rc1-linux-amd64.tar.gz
if [[ ! -e "$rcArchive" ]];then
 z=$(mktemp "$tool/rc.XXXXXX")
 curl -fLsS --retry 2 --max-time 180 https://go.dev/dl/go1.28rc1.linux-amd64.tar.gz -o "$z"
 test "$(stat -c%s "$z")" = 75226105
 printf '5c92e3a1f302de11de60a77b8ce7947f5ac9af3b9b42902b105ea480ccc62665  %s\n' "$z"|sha256sum -c -
 mv -n "$z" "$rcArchive"
fi
test "$(stat -c%s "$rcArchive")" = 75226105
printf '5c92e3a1f302de11de60a77b8ce7947f5ac9af3b9b42902b105ea480ccc62665  %s\n' "$rcArchive"|sha256sum -c - >"$out/rc-toolchain.sha256"
tar -xzf "$rcArchive" -C "$tool"
test "$("$tool/go/bin/go" version)" = 'go version go1.28rc1 linux/amd64'
mkdir -p "$build/src" "$build/tmp"
cp owner263/zeros3.go owner263/go.mod "$build/src/"
cp studies/5495/reference_test.go "$build/src/qualification_test.go"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2 GOGC=90 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GO111MODULE=on GOTMPDIR="$build/tmp" TMPDIR="$build/tmp" ZS_PYPI5476="$r/fixtures/pypi4979/events.jsonl.gz"
export GOEXPERIMENT=''
cd "$build/src"
status=0
for version in stable rc;do
 if [[ "$version" == stable ]];then go=/tmp/zs-go1275/go/bin/go;else go="$tool/go/bin/go";fi
 export GOCACHE="$build/cache-$version";mkdir -p "$GOCACHE"
 "$go" version >"$out/$version-version.txt"
 # Cache is private and starts empty. Never clear the normal native queue cache.
 driver="$r/studies/5509/bench.py"
 set +e
 python "$driver" "$out/$version-cold.json" "$build/engine" "$go" build -buildvcs=false -trimpath -p 2 -o "$build/engine" .
 rc=$?
 set -e
 if [[ "$rc" != 0 ]];then status=1;rm -rf -- "$GOCACHE";continue;fi
 rm "$build/engine"
 if ! python "$driver" "$out/$version-warm.json" "$build/engine" "$go" build -buildvcs=false -trimpath -p 2 -o "$build/engine" .;then status=1;fi
 rm -f "$build/engine"
 if python "$driver" "$out/$version-test-build.json" "$build/qualification.test" "$go" test -buildvcs=false -trimpath -p 2 -c -o "$build/qualification.test" .;then
  if ! python "$driver" "$out/$version-test-run.json" - "$build/qualification.test" -test.run '^TestNativeFactorAdmission5495$' -test.v -test.timeout=20m;then status=1;fi
 else status=1;fi
 rm -f "$build/qualification.test"
 # Only our disposable, unique cache; never delete another native stage or receipt.
 rm -rf -- "$GOCACHE"
done
echo "$status" >"$out/native-reference.exit";exit "$status"
