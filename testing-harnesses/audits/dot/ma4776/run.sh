#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 8>resume-df103-current.lock; flock -w 7200 8
exec 9>native-stage-0329.lock; flock -w 7200 9
pin="$root/owner-df123124/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1200000000 --age-hours .14 >&2
. ./run-tools/native-build-room.sh
native_build_room 760
out="$root/ma4776"; mkdir -p "$out/raw" "$out/stores" "$out/tmp"
findmnt -no FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-ma4776.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
mkdir -p "$tmp/src" "$tmp/gotmp"
export TMPDIR="$tmp/gotmp" GOTMPDIR="$tmp/gotmp"
for f in "$pin"/*; do
 case "${f##*/}" in
   zeros3.go) cp -- "$f" "$tmp/src/zeros3.go";;
   *) ln -s -- "$f" "$tmp/src/${f##*/}";;
 esac
done
cd "$tmp/src"
test "$(git hash-object zeros3.go)" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
python3 "$out/generate.py" "$pin/zeros3.go" zeros3.go
cp "$out/check.go" zeros3_ma4776_test.go
gofmt -w zeros3.go zeros3_ma4776_test.go
base="$(go version);$(sha256sum zeros3.go zeros3_ma4776_test.go "$root/owner-df123124/manifest.json");$(cat "$out/raw/storage-fstype.txt")"
tests='^TestMA4776DeleteAllocationDecomposition$'
for lane in focus race;do
  flags=(); if [[ "$lane" == race ]]; then flags+=(-race '-ldflags=-s -w'); fi
  exe="$out/tmp/$lane.test"
  export AUDIT_INPUT_KEY="$base"
  run_executable_phase "$lane-binary" "$out/raw/$lane-binary.log" "$exe" go test "${flags[@]}" -c -o "$exe" .
  export AUDIT_INPUT_KEY="$base;$(sha256sum "$exe")"
  run_phase "owner-$lane" "$out/raw/owner-$lane.log" env TMPDIR="$out/stores" "$exe" -test.count=1 -test.v -test.run "$tests"
done
for lane in focus race;do
  exe="$out/tmp/$lane.test"
  export AUDIT_INPUT_KEY="$base;$(sha256sum "$exe")"
  run_phase "delete-$lane" "$out/raw/delete-$lane.log" env MA4776_VARIANT=7 TMPDIR="$out/stores" "$exe" -test.count=1 -test.v -test.run '^TestDeleteObjects'
done
printf '0\n' >"$out/run.exit"
