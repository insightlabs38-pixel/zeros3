#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df121122/upstream/zeros3.go"
test "$(git hash-object "$base")" = 3b2c46962e26fab7be202164469df936a8bc9c11
out="$root/ma4690";mkdir -p "$out/raw"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GO111MODULE=off GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-ma4690.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
cd "$tmp"
cp "$out/check.go" main.go
python3 "$out/generate.py" "$base" dto.go
gofmt -w main.go dto.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum main.go dto.go);$(git hash-object "$base")"
run_phase native "$out/raw/native.log" go run main.go dto.go
printf '0\n' >"$out/run.exit"
