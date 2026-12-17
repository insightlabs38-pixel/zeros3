#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
out="$root/ma4830";mkdir -p "$out/raw"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
t="$(mktemp -d /tmp/zs-ma4830-portable.XXXXXX)";trap 'rm -rf -- "$t"' EXIT
export TMPDIR="$t" GOTMPDIR="$t"
python3 "$root/ma4826/extract.py" "$pin/zeros3.go" "$t/owner_codec.go"
cp "$root/ma4826/portable_test.go" "$t/portable_test.go"
cp "$out/length_test.go" "$t/length_test.go"
cd "$t"
gofmt -w owner_codec.go portable_test.go length_test.go
export AUDIT_INPUT_KEY="$(python3 "$root/run-tools/hash-phase-inputs.py"  --file owner-codec=owner_codec.go --file previous=portable_test.go --file fixtures=length_test.go --file "owner=$root/owner-df123124/manifest.json"  --file "go-executable=$(command -v go)" --value "toolchain=$(go version)" --value "go-flags=$GOFLAGS")"
run_phase owner-focus "$out/raw/owner-focus.log" go test -count=1 -v -run '^TestMA4830' owner_codec.go portable_test.go length_test.go
run_phase owner-race "$out/raw/owner-race.log" go test -race -count=1 -v -run '^TestMA4830' owner_codec.go portable_test.go length_test.go
printf '0\n' >"$out/run.exit"
