#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df123124/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1200000000 --age-hours .20 >&2
out="$root/ma4802";mkdir -p "$out/raw" "$out/stores"
findmnt -no FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
export MA4802_FS="$out/stores"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-ma4802.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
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
python3 "$root/ma4802/generate.py" "$pin/zeros3.go" zeros3.go
cp "$out/check.go" zeros3_ma4802_test.go
gofmt -w zeros3_ma4802_test.go
export AUDIT_INPUT_KEY="$(python3 "$root/run-tools/hash-phase-inputs.py"  --file engine=zeros3.go --file fixtures=zeros3_ma4802_test.go  --file "owner=$root/owner-df123124/manifest.json" --file "go-executable=$(command -v go)"  --value "toolchain=$(go version)" --value "go-flags=$GOFLAGS" --value "gomaxprocs=$GOMAXPROCS"  --value "storage=$(cat "$out/raw/storage-fstype.txt")")"
run_phase owner-focus "$out/raw/owner-focus.log" go test -count=1 -v -run '^TestMA4802' zeros3.go zeros3_ma4802_test.go
run_phase owner-race "$out/raw/owner-race.log" go test -race -count=1 -v -run '^TestMA4802' zeros3.go zeros3_ma4802_test.go
printf '0\n' >"$out/run.exit"
