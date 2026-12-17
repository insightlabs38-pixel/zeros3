#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1300000000 --age-hours .16 >&2
tooltmp="$(mktemp -d /tmp/zs-ma4798.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
out="$root/ma4798";mkdir -p "$out/raw" "$out/tmp" "$out/stores"
python3 "$out/generate.py" "$pin/zeros3.go" "$tooltmp/zeros3.go"
gofmt -w "$tooltmp/zeros3.go"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$pin/zeros3.go" "$tooltmp/zeros3.go")"
run_executable_phase stock-binary "$out/raw/stock-binary.log" "$out/tmp/stock" go build -o "$out/tmp/stock" "$pin/zeros3.go"
run_executable_phase candidate-binary "$out/raw/candidate-binary.log" "$out/tmp/candidate" go build -o "$out/tmp/candidate" "$tooltmp/zeros3.go"
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$out/tmp/stock" "$out/tmp/candidate" "$out/check.py")"
run_phase live-cli "$out/raw/live-cli.log" python3 "$out/check.py" "$out/tmp/stock" "$out/tmp/candidate" "$out/stores"
printf '0\n' >"$out/run.exit"
