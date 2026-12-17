#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 8>resume-df103-current.lock; flock -w 5100 8
exec 9>native-stage-0329.lock; flock -w 5100 9
base="$root/owner-df123124/upstream/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma4972/run.exit || exit 0
if (( $(df -m .|awk 'NR==2{print $4}') < 165 ));then
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 380000000 --age-hours 0 >&2
fi
out="$root/ma4972"
t="$(mktemp -d /tmp/zs-placement-path-ledger.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
mkdir -p "$out"/{raw,tmp,stores}
. ./run-tools/run_phase.sh
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
. ./run-tools/select-test-output.sh
python3 ma4972/extract.py "$base" "$t/clean.go"
cp ma4972/check.go "$t/clean_test.go"
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOTOOLCHAIN=local GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2
(cd "$t"
 original="$(go version);$(sha256sum clean.go clean_test.go)"
 for lane in focus race; do
  args=();if [[ "$lane" == race ]];then args+=(-race '-ldflags=-s -w');fi
  export AUDIT_INPUT_KEY="$original"
  exe="$(select_test_output "$out/tmp/owner-$lane.test" "$out/raw/$lane-binary.log" "$lane-binary")"
  run_executable_phase "$lane-binary" "$out/raw/$lane-binary.log" "$exe" go test "${args[@]}" -c -o "$exe" clean.go clean_test.go
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
  run_phase "owner-$lane" "$out/raw/owner-$lane.log" env TMPDIR="$out/stores" "$exe" -test.v -test.count=1 -test.run '^TestMA4972'
 done
)
printf '0\n' >"$out/run.exit"
