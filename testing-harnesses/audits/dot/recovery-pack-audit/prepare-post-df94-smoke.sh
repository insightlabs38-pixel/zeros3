#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"
if [[ "${MA_READONLY_PROOF_NOW:-0}" != 1 ]];then exec 9>native-stage-0329.lock; flock -w 3600 9;fi
home="$r/recovery-pack-audit"
version="$(readlink -f "$r/../toolchain/go")"
t="$(mktemp -d /tmp/zeros3-prepare-df94.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
cp "$home/queue-inputs.json" "$t/pins.json"
for lane in first repeat;do
 echo "Prepare $lane"
 python3 "$home/prepare.py" "$r/restore-690e/base.tar.gz" "$r/lr803/fixture" "$version" "$t/w"
done
cmp "$home/queue-inputs.json" "$t/pins.json"
cp "$t/pins.json" "$t/w/recovery-pack-audit/queue-inputs.json"
(cd "$t/w"; bash ma3044/upstream-overlay.sh; while read -r s p;do test "$(git hash-object "ma3044/upstream/$p")" = "$s";echo "$s $p";done <ma3044/upstream-root.git-blobs)
python3 "$t/w/recovery-pack-audit/resume-maintenance.py" "$t/w" >"$t/status"
grep -E '^ma30(37|39|40|41|42|44|45|46|47|48|49|50) ' "$t/status"
grep -q '^ma3040 durable_reuse' "$t/status"
grep -q '^ma3041 held_by_gate' "$t/status"
test -z "$(find "$t/w" -name run.exit -print -quit)"
echo "No native completion markers created."
printf 'altered\n' >>"$t/w/ma3040/raw/byte-proof.txt"
python3 "$t/w/recovery-pack-audit/resume-maintenance.py" "$t/w" >"$t/mismatch"
grep '^ma3040 receipt_diverged' "$t/mismatch"
