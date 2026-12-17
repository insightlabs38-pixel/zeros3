#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 8>resume-df103-current.lock; flock -w 5100 8
exec 9>native-stage-0329.lock; flock -w 5100 9
base="$root/owner-df123124/upstream/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma4964/run.exit || exit 0
out="$root/ma4964"
t="$(mktemp -d /tmp/zs-remote-registration-roster.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
mkdir -p "$out"/{raw,tmp,stores}
. ./run-tools/run_phase.sh
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
. ./run-tools/select-test-output.sh
python3 ma4964/extract.py "$base" "$t/clean.go"
cp ma4964/check.go "$t/clean_test.go"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOTOOLCHAIN=local GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2
(cd "$t"
 original="$(go version);$(sha256sum clean.go clean_test.go)"
 for lane in focus race; do
  args=();if [[ "$lane" == race ]];then args+=(-race '-ldflags=-s -w');fi
  export AUDIT_INPUT_KEY="$original"
  exe="$(select_test_output "$out/tmp/owner-$lane.test" "$out/raw/$lane-binary.log" "$lane-binary")"
  run_executable_phase "$lane-binary" "$out/raw/$lane-binary.log" "$exe" go test "${args[@]}" -c -o "$exe" clean.go clean_test.go
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
  run_phase "owner-$lane" "$out/raw/owner-$lane.log" env TMPDIR="$out/stores" "$exe" -test.v -test.count=1 -test.run '^TestMA4964'
 done
)
printf '0\n' >"$out/run.exit"
