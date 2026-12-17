#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 7200 8
exec 9>native-stage-0329.lock;flock -w 7200 9
pin="$root/owner-df121122/upstream"
test "$(git hash-object "$pin/zeros3.go")" = 3b2c46962e26fab7be202164469df936a8bc9c11
python3 run-tools/inspect-checked-phases.py --owner owner-df121122 --require-run-pin --require stamp,focus-binary,race-binary,owner-focus,owner-race,authority-focus,linux-amd64,linux-arm64 ma4760 >/dev/null
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1200000000 --age-hours .20 >&2
out="$root/ma4762";mkdir -p "$out/raw" "$out/fixtures"
findmnt -no FSTYPE -T "$out/fixtures" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false"
tmp="$(mktemp -d /tmp/zs-ma4762.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
mkdir -p "$tmp/src" "$tmp/gotmp";export TMPDIR="$out/fixtures" GOTMPDIR="$tmp/gotmp" MA4762_FS="$out/fixtures"
for f in "$pin"/*;do
 case "${f##*/}" in zeros3.go) ;; *) ln -s -- "$f" "$tmp/src/${f##*/}";; esac
done
patch --batch -o "$tmp/src/zeros3.go" "$pin/zeros3.go" "$root/ma4760/candidate-remote-raw-contiguous-carry.patch"
test "$(git hash-object "$tmp/src/zeros3.go")" = "$(cat "$root/ma4760/raw/engine.blob")"
cp "$out/check.go" "$tmp/src/zeros3_ma4762_test.go"
cd "$tmp/src"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_ma4762_test.go "$root/owner-df121122/manifest.json");$(cat "$out/raw/storage-fstype.txt")"
run_phase owner-focus "$out/raw/owner-focus.log" go test -count=1 -v -run '^TestMA4762RemoteRepackProcessCuts$' .
# The go test driver sets the child's TMPDIR to its own build temp.
# Run the verified race executable directly with the ext4 fixture temp.
mkdir -p "$out/test-bin"
exe="$out/test-bin/remote-race.test"
run_executable_phase race-binary "$out/raw/race-binary.log" "$exe" go test -race -c -o "$exe" .
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$exe")"
run_phase owner-race "$out/raw/owner-race.log" env TMPDIR="$out/fixtures" "$exe" -test.count=1 -test.v -test.run '^TestMA4762RemoteRepackProcessCuts$'
printf '0\n' >"$out/run.exit"
