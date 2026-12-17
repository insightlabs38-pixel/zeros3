#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 8>resume-df103-current.lock; flock -w 3200 8
exec 9>native-stage-0329.lock; flock -w 3200 9
base="$root/owner-df123124/upstream"
test "$(git hash-object "$base/zeros3.go")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test "$(git hash-object "$base/go.mod")" = 09e4dd65a72eddfb3bb72c77194adda5226883e4
test ! -f ma4948/run.exit || exit 0
out="$root/ma4948"
mkdir -p "$out"/{raw,tmp,stores}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1000000000 --age-hours .12 >&2
if (( $(df -m . | awk 'NR==2{print $4}') < 620 )); then
 python3 run-tools/cache-reclaim.py "$d/cache" --min-free 850000000 --age-hours 0 >&2
fi
. ./run-tools/native-build-room.sh
native_build_room 760
. ./run-tools/run_phase.sh
. ./run-tools/select-test-output.sh
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GO111MODULE=on GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2
t="$(mktemp -d /tmp/zs-checkpoint-open-control.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
mkdir -p "$t/buildtmp"
export TMPDIR="$t/buildtmp" GOTMPDIR="$t/buildtmp"
python3 ma4944/generate.py "$base/zeros3.go" "$t/callback-probe.txt"
python3 ma4948/generate.py "$t/callback-probe.txt" "$t/zeros3.go"
gofmt -w "$t/zeros3.go"
python3 run-tools/extract-peer-probe-fixture.py "$base/zeros3_test.go" "$t/fixture_test.go"
cp "$base/go.mod" "$t"
cp "$out/check.go" "$t/probe_test.go"
git hash-object "$t/fixture_test.go" > "$out/raw/fixture.blob"
findmnt -no FSTYPE -T "$out/stores" > "$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
(cd "$t"
 original="$(go version);$(sha256sum zeros3.go fixture_test.go probe_test.go go.mod)"
 for p in focus race;do
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 460 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 730000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 730)
  fi
  args=();if [[ "$p" == race ]];then args+=(-race '-ldflags=-s -w');fi
  exe="$(select_test_output "$out/tmp/owner-$p.test" "$out/raw/$p-binary.log" "$p-binary")"
  export AUDIT_INPUT_KEY="$original"
  run_executable_phase "$p-binary" "$out/raw/$p-binary.log" "$exe" env GOGC=30 GOMEMLIMIT=1800MiB go test "${args[@]}" -c -o "$exe" .
  if (( $(df -m "$out/stores"|awk 'NR==2{print $4}') < 390 )); then
   python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 620000000 --age-hours 0 >&2
   (cd "$root"; . ./run-tools/native-build-room.sh; native_build_room 620)
  fi
  export AUDIT_INPUT_KEY="$original;$(sha256sum "$exe")"
  run_phase "owner-$p" "$out/raw/owner-$p.log" env TMPDIR="$out/stores" "$exe" -test.v -test.count=1 -test.run '^TestMA4948'
 done
)
printf '0\n' >"$out/run.exit"
