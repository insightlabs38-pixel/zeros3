#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 3200 8
exec 9>native-stage-0329.lock;flock -w 3200 9
base="$root/owner-df123124/upstream/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma5014/run.exit || exit 0
grep -qx 0 ma5006/run.exit
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require live-cli ma5006 >/dev/null
out="$root/ma5014"
mkdir -p "$out"/{src,raw,tmp,stores}
findmnt -n -f -o FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 700000000 --age-hours 0 >&2
. ./run-tools/native-build-room.sh
native_build_room 630
. ./run-tools/run_phase.sh
export PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GO111MODULE=off GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2
t="$(mktemp -d /tmp/zs-quiet-keep-cli.XXXXXX)";trap 'rm -rf -- "$t"' EXIT
export TMPDIR="$t" GOTMPDIR="$t"
python3 ma5014/generate.py "$base" "$t/unstamped.go"
gofmt -w "$t/unstamped.go"
cd ma5014/src
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$t/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go)"
. "$root/run-tools/select-cross-output.sh"
target="$(AUDIT_PREARM_CROSS_SCRATCH=1 select_cross_output amd64 ../tmp/build-amd64)"
run_executable_phase linux-amd64 "$out/raw/linux-amd64.log" "$target" bash "$root/run-tools/with-native-receipt-room.sh" "$d/cache" "$out/stores" env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build '-ldflags=-s -w' -o "$target" zeros3.go
real_target="$(realpath -- "$target")"
cd "$root"
# The compiled candidate is already sealed. Reclaim only rebuildable cache
# and previously verified old outputs before exercising the real PUT floor.
python3 "$root/run-tools/cache-reclaim.py" "$d/cache" --min-free 300000000 --age-hours 0 >&2
native_build_room 290
read -r total free < <(df -B1 "$out/stores"|awk 'NR==2{print $2,$4}')
floor=$(( total / 100 ))
if (( floor < (4<<20) ));then floor=$((4<<20));fi
if (( floor > (256<<20) ));then floor=$((256<<20));fi
if (( floor > total/4 ));then floor=$((total/4));fi
if (( free < floor + (20<<20) )); then
    printf 'CLI fixture needs headroom above the unchanged filesystem floor (free %s, floor %s)\n' "$free" "$floor" >&2
    exit 75
fi
export AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$real_target" ma5014/expected-driver.py ma5006/check.py)"
run_phase live-cli "$out/raw/live-cli.log" python3 ma5014/expected-driver.py "$real_target" "$out/stores"
printf '0\n' >"$out/run.exit"
