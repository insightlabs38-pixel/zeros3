#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2110/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$PWD/recovery-df80-81-4074ce8"
log="$PWD/ma2110/raw/launcher.log"
stage="$PWD/ma2110/pinned-producer-launcher.sh"
cache="$PWD/run-tools/pinned-producer-cache"
mkdir "$tmp/a" "$tmp/b"
first="$(date +%s%N)"
one="$(bash "$stage" "$base" "$cache" 2>"$log")"
second="$(date +%s%N)"
two="$(bash "$stage" "$base" "$cache" 2>>"$log")"
third="$(date +%s%N)"
test "$one" = "$two"
printf 'first_ns=%s reuse_ns=%s\n' "$((second-first))" "$((third-second))" >>"$log"
cp "$base/zeros3.go" "$tmp/a/zeros3.go"
cp "$base/zeros3.go" "$tmp/b/zeros3.go"
python3 ma2105/generate.py "$tmp/a/zeros3.go"
python3 ma2105/generate.py "$tmp/b/zeros3.go"
gofmt -w "$tmp/a/zeros3.go" "$tmp/b/zeros3.go"
(cd "$tmp/a"; ZEROS3_PRODUCER_UPDATE=1 "$one" -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >>"$log" 2>&1
(cd "$tmp/b"; ZEROS3_PRODUCER_UPDATE=1 "$two" -test.run '^TestDF45ProducerIdentity$' -test.timeout 90s) >>"$log" 2>&1
cmp "$tmp/a/zeros3.go" "$tmp/b/zeros3.go"
cmp "$tmp/a/zeros3.go" ma2105/src/zeros3.go
name="$(git hash-object "$tmp/a/zeros3.go")"
printf 'exact_candidate=%s binary_bytes=%s\n' "$name" "$(stat -c%s "$one")" >>"$log"
printf '0\n' >ma2110/run.exit
