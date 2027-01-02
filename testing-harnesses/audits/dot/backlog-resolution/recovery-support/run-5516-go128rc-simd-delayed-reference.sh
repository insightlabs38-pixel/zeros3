#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out="$r/studies/5516/out"
mkdir -p "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
sha256sum -c "$out/inputs-preflight.sha256"
if ! test -f /tmp/zs-siftsmall5313.tgz;then curl -fLsS --retry 2 --max-time 120 https://github.com/TileDB-Inc/TileDB-Vector-Search/releases/download/0.0.1/siftsmall.tgz -o /tmp/zs-siftsmall5313.tgz;fi
if ! test -f /tmp/zs-caida5484/as-caida.tar.gz;then mkdir -p /tmp/zs-caida5484;curl -fLsS --retry 2 --max-time 180 https://snap.stanford.edu/data/as-caida.tar.gz -o /tmp/zs-caida5484/as-caida.tar.gz;fi
sha256sum -c "$out/fixture.sha256"
python studies/5485/produce.py > "$out/window-producer.txt"
python studies/5501/produce.py > "$out/producer.txt"
tool=$(mktemp -d /workspace/scratch/59970b1bf780/go128rc5516.XXXXXX)
build=$(mktemp -d /tmp/zs-simd-bench5516.XXXXXX)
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
export GOCACHE="$build/cache" GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2 GOGC=90 GOAMD64=v1 CGO_ENABLED=0 ZS_SIMD5501=/tmp/zs-simd5501 GOEXPERIMENT=''
mkdir -p "$GOCACHE";cp studies/5516/reference_test.go "$build/";cd "$build"
printf 'module simdref\ngo 1.28\n' > go.mod
set +e
"$tool/go/bin/go" test -c -o "$build/reference.test" . >"$out/build.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/build.exit"
test "$rc" = 0 || { echo "$rc" >"$out/native-reference.exit";exit "$rc"; }
status=0
for config in native 128 256;do
 if [[ "$config" != native ]];then
  width=$(grep -o "vectorBits[0-9]*" "$out/native.txt" | head -1 | sed "s/vectorBits//" || true)
  if [[ -z "$width" || "$config" -ge "$width" ]];then echo "not a smaller supported vector width (native ${width:-unknown})" >"$out/$config.skipped";continue;fi
 fi
 set +e
 if [[ "$config" == native ]];then env -u GODEBUG "$build/reference.test" -test.run '^TestDelayedSIMDKernels5516$' -test.v >"$out/$config.txt" 2>&1
 else GODEBUG="simd=$config" "$build/reference.test" -test.run '^TestDelayedSIMDKernels5516$' -test.v >"$out/$config.txt" 2>&1;fi
 rc=$?;set -e;echo "$rc" >"$out/$config.exit";if [[ $rc != 0 ]];then status=1;fi
done
echo "$status" >"$out/native-reference.exit";exit "$status"
