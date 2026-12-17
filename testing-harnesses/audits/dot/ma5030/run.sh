#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD";d="$(dirname "$root")"
exec 8>resume-df103-current.lock;flock -w 5500 8
exec 9>native-stage-0329.lock;flock -w 5500 9
test "$(git hash-object owner-df123124/upstream/zeros3.go)" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
test ! -f ma5030/run.exit || exit 0
python3 run-tools/inspect-checked-phases.py --owner owner-df123124 --require-run-pin --require stamp,linux-amd64,live-cli ma5014 >/dev/null
test "$(cat ma4798/run.exit)" = 0
out="$root/ma5030"
mkdir -p "$out"/{raw,stores}
findmnt -n -f -o FSTYPE -T "$out/stores" >"$out/raw/storage-fstype.txt"
grep -qx ext4 "$out/raw/storage-fstype.txt"
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 340000000 --age-hours 0 >&2
. ./run-tools/native-build-room.sh; native_build_room 300
read -r total free < <(df -B1 "$out/stores"|awk 'NR==2{print $2,$4}')
floor=$(( total / 100 ))
if (( floor < (4<<20) ));then floor=$((4<<20));fi
if (( floor > (256<<20) ));then floor=$((256<<20));fi
if (( floor > total/4 ));then floor=$((total/4));fi
if (( free < floor + (16<<20) )); then
    printf 'Real ext4 headroom not sufficient above the unchanged floor: %s / %s bytes\n' "$free" "$floor" >&2
    exit 75
fi
t="$(mktemp -d /tmp/zs-paired-quiet-warm.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
stockwant="$(cat ma4798/raw/stock-binary.log.stock-binary-artifact.sha256)"
trialwant="$(cat ma5014/raw/linux-amd64.log.linux-amd64-artifact.sha256)"
printf '%s
%s
' "$stockwant" "$trialwant" |grep -Ecx '[0-9a-f]{64}' |grep -qx 2
gzip -dc ma4798/tmp/stock.gz >"$t/stock"
chmod 0700 "$t/stock"
if [[ -f ma5014/tmp/build-amd64.tmpfs-path ]];then
 candidate="$(cat ma5014/tmp/build-amd64.tmpfs-path)"
else
 candidate="$root/ma5014/tmp/build-amd64"
fi
test "$(sha256sum "$t/stock"|cut -d' ' -f1)" = "$stockwant"
test "$(sha256sum "$candidate"|cut -d' ' -f1)" = "$trialwant"
printf '%s  %s\n' "$stockwant" stock "$trialwant" candidate >"$out/raw/cli-executables.sha256"
export GOMAXPROCS=2
export AUDIT_INPUT_KEY="GOMAXPROCS=2;stock=$stockwant;candidate=$trialwant;$(sha256sum ma5006/check.py ma5020/check.py ma5030/check.py owner-df123124/manifest.json)"
. ./run-tools/run_phase.sh
run_phase live-cli "$out/raw/live-cli.log" python3 "$out/check.py" "$t/stock" "$candidate" "$out/stores"
printf '0\n' >"$out/run.exit"
