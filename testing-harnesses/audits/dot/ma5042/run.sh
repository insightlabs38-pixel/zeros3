#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 5500 8
exec 9>native-stage-0329.lock;flock -w 5500 9
base=owner-df123124/upstream/zeros3.go
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma5042/run.exit || exit 0
out="$root/ma5042"
mkdir -p "$out"/{raw,tmp}
export PATH="$d/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOCACHE="$d/cache" GOMAXPROCS=2 GO111MODULE=off GOFLAGS='-p=1 -buildvcs=false'
t="$(mktemp -d /tmp/zs-retire-ready-buffer.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
python3 ma5042/extract.py "$base" "$t/swap.go"
cp ma5042/check.go "$t/swap_test.go"
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$base" ma5038/generate.py ma5042/extract.py ma5042/check.go owner-df123124/manifest.json)"
export GOTMPDIR="$t" TMPDIR="$t"
(cd "$t"
run_phase focus "$out/raw/focus.log" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/raw" go test -count=1 -v .
run_phase race "$out/raw/race.log" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/raw" go test -race -count=1 -v .
run_phase bench "$out/raw/bench.log" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/raw" go test -run '^$' -bench '^BenchmarkMA5042ReadyBuffer$' -benchtime=60ms -count=5 .
)
printf '0\n' >"$out/run.exit"
