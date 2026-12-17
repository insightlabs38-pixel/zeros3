#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df121122/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 3b2c46962e26fab7be202164469df936a8bc9c11
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1200000000 --age-hours .20 >&2
out="$root/ma4738";mkdir -p "$out/raw" "$out/stores"
findmnt -no FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA4738_FS="$out/stores"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-ma4738.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
mkdir -p "$tmp/src" "$tmp/gotmp"
export TMPDIR="$tmp/gotmp" GOTMPDIR="$tmp/gotmp"
for f in "$pin"/*; do
 case "${f##*/}" in
  zeros3.go) cp -- "$f" "$tmp/src/zeros3.go";;
  *) ln -s -- "$f" "$tmp/src/${f##*/}";;
 esac
done
cd "$tmp/src"
test "$(git hash-object zeros3.go)" = 3b2c46962e26fab7be202164469df936a8bc9c11
cp "$out/check.go" zeros3_ma4738_test.go
cp "$root/run-tools/isolated-store-helpers.go" zeros3_isolated_store_test.go
cp "$root/run-tools/isolated-remote-helpers.go" zeros3_isolated_remote_test.go
python3 "$root/ma4732/generate.py" "$pin/zeros3.go" "$tmp/guarded.go"
python3 "$out/generate.py" "$pin/zeros3.go" "$tmp/guarded.go" zeros3_ma4738_variant_test.go
gofmt -w zeros3_ma4738*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4738_variant_test.go zeros3_ma4738_test.go zeros3_isolated_store_test.go zeros3_isolated_remote_test.go "$root/owner-df121122/manifest.json");$(cat "$out/raw/storage-fstype.txt")"
run_phase owner-focus "$out/raw/owner-focus.log" go test -count=1 -v -run '^TestMA4738WholePlanner$' zeros3.go zeros3_ma4738_variant_test.go zeros3_ma4738_test.go zeros3_isolated_store_test.go zeros3_isolated_remote_test.go
run_phase owner-race "$out/raw/owner-race.log" go test -race -count=1 -v -run '^TestMA4738WholePlanner$' zeros3.go zeros3_ma4738_variant_test.go zeros3_ma4738_test.go zeros3_isolated_store_test.go zeros3_isolated_remote_test.go
printf '0\n' >"$out/run.exit"
