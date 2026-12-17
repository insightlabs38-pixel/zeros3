#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
base="$root/owner-df123124/upstream/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma4872/run.exit || exit 0
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require owner-focus,owner-race ma4864 >/dev/null
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
tooltmp="$(mktemp -d /tmp/zs-describe-copy-isolate.XXXXXX)"
trap 'rm -rf -- "$tooltmp"' EXIT
export TMPDIR="$tooltmp" GOTMPDIR="$tooltmp"
mkdir -p ma4872/{raw,tmp,stores}
python3 ma4872/extract.py "$base" "$tooltmp/server.go"
cp ma4872/check.go "$tooltmp/server_test.go"
out="$root/ma4872"
. ./run-tools/select-test-output.sh
(cd "$tooltmp"
 original="$(go version);$(sha256sum server.go server_test.go)"
 for p in focus race;do
  args=();if [[ "$p" == race ]]; then args+=(-race '-ldflags=-s -w');fi
  exe="$(select_test_output "$out/tmp/owner-$p.test" "$out/raw/$p-binary.log" "$p-binary")"
  export AUDIT_INPUT_KEY="$original"
  run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" go test "${args[@]}" -c -o "$exe" server.go server_test.go
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
  run_phase "owner-$p" "$out/raw/owner-$p.log" env TMPDIR="$out/stores" "$exe" -test.count=1 -test.v -test.run '^TestMA4872Isolate$'
 done
)
printf '0\n' >ma4872/run.exit
