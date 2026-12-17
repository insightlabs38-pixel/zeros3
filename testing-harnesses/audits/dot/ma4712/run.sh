#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 8>resume-df103-current.lock; flock -w 7200 8
exec 9>native-stage-0329.lock; flock -w 7200 9
pin="$root/owner-df121122/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 3b2c46962e26fab7be202164469df936a8bc9c11
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1200000000 --age-hours .20 >&2
out="$root/ma4712"
mkdir -p "$out/raw"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
temp="$(mktemp -d /tmp/zs-ma4712.XXXXXX)"
trap 'rm -rf -- "$temp"' EXIT
mkdir -p "$temp/src" "$temp/gotmp"
export TMPDIR="$temp/gotmp" GOTMPDIR="$temp/gotmp"
for f in "$pin"/*; do
    case "${f##*/}" in
        zeros3.go) cp -- "$f" "$temp/src/zeros3.go" ;;
        *) ln -s -- "$f" "$temp/src/${f##*/}" ;;
    esac
done
test "$(git hash-object "$temp/src/zeros3.go")" = 3b2c46962e26fab7be202164469df936a8bc9c11
cp "$out/check.go" "$temp/src/zeros3_ma4712_test.go"
cp "$out/metadata.go" "$temp/src/zeros3_ma4712_metadata_test.go"
python3 "$out/generate.py" "$pin/zeros3.go" "$temp/src/zeros3_ma4712_variant_test.go"
gofmt -w "$temp"/src/zeros3_ma4712*go
cd "$temp/src"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3*.go go.mod | sha256sum);$(sha256sum "$root/owner-df121122/manifest.json")"
run_phase owner-focus "$out/raw/owner-focus.log" go test -count=1 -v -run '^Test(MA4712)' .
# Keep the compiler in GOTMPDIR, but give the signed mock endpoint a
# separate local fixture directory; the first race run got HTTP 507.
mkdir -p "$out/native-temp"
findmnt -no FSTYPE -T "$out/native-temp" >"$out/raw/race-storage-fstype.txt"
grep -qx ext4 "$out/raw/race-storage-fstype.txt"
run_phase owner-race "$out/raw/owner-race.log" env TMPDIR="$out/native-temp" go test -race -count=1 -v -run '^Test(MA4712)' .
printf '0\n' >"$out/run.exit"
