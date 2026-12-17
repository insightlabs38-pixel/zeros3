#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 7>resume-df123124-queue.lock; flock -w 4200 7
exec 8>resume-df103-current.lock; flock -w 4200 8
exec 9>native-stage-0329.lock; flock -w 4200 9
pin="$root/owner-df123124/upstream"
base="$pin/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test "$(git hash-object "$pin/go.mod")" = 09e4dd65a72eddfb3bb72c77194adda5226883e4
out="$root/lr1198"
mkdir -p "$out"/{raw,tmp,stores}
if (( $(df -m .|awk 'NR==2{print $4}') < 680 )); then
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 850000000 --age-hours 0 >&2
fi
t="$(mktemp -d /tmp/zs-peer-anchored-pacing.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
export GO111MODULE=on GOCACHE="$d/cache" GOTOOLCHAIN=local GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GOFLAGS="-p=1 -buildvcs=false"
cp "$base" "$pin/go.mod" "$t"
python3 "$root/lr1196/generate.py" "$root/lr1194/check.go" "$t/probe-previous.txt"
python3 "$out/generate.py" "$t/probe-previous.txt" "$t/probe_test.go"
gofmt -w "$t/probe_test.go"
python3 run-tools/extract-peer-probe-fixture.py "$pin/zeros3_test.go" "$t/fixture_test.go"
git hash-object "$t/fixture_test.go" > "$out/raw/fixture.blob"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
. ./run-tools/run_phase.sh
(cd "$t"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go go.mod fixture_test.go probe_test.go)"
 run_executable_phase probe-binary "$out/raw/probe-binary.log" "$out/tmp/probe.test" env GOGC=35 GOMEMLIMIT=1800MiB go test -c -o "$out/tmp/probe.test" .
 if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 620 )); then
  python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 760000000 --age-hours 0 >&2
 fi
 if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 380 )); then
  (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 680)
 fi
 test "$(df -m "$out/stores"|awk 'NR==2{print $4}')" -ge 380
 export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$out/tmp/probe.test")"
 run_phase probe "$out/raw/probe.log" env TMPDIR="$out/stores" "$out/tmp/probe.test" -test.v -test.count=1 -test.run '^TestLR1198AnchoredPacedPeers$'
)
printf '0\n' >lr1198/run.exit
