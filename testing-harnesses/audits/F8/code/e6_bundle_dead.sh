#!/usr/bin/env bash
# E6: remote bytes held by dead members of a partly live bundle. K keys with V
# versions each (1.2 MB, own packs) are bundled per prune cohort; pruning all
# but the newest version kills V-1 members of each bundle.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f8lib.sh"
K=${K:-4} V=${V:-4} SIZE=1200000
rbytes() { s3 GET "http://127.0.0.1:$BPORT/f8remote?list-type=2" $RAK $RSK | grep -o '<Size>[0-9]*</Size>' | sed 's/<[^>]*>//g' | awk '{s+=$1} END {print s+0}'; }
python3 -I "$HERE/gen_bodies.py" "$W/bodies" $((K*V)) $SIZE 8
start_backend; start_local; s3 PUT "http://127.0.0.1:$LPORT/b" $AK $SK -o /dev/null
i=0; for v in $(seq $V); do for k in $(seq $K); do put_obj "key$k" "$W/bodies/k$(printf %03d $i)"; i=$((i+1)); done; done
stop_local
"$ZBIN" tier move -store "$W/store" -from hot -to cold -all -apply -json >/dev/null 2>&1
"$ZBIN" remote init -store "$W/store" -endpoint "http://127.0.0.1:$BPORT" -bucket f8remote -prefix f8 -region $REG
"$ZBIN" remote offload -store "$W/store" -apply -json -bundle-below 2097152 -bundle-target 8388608 2>&1 | tr -d ' \n' | grep -oE '"(packs|objects|bundles|pack_bytes|object_bytes)":[0-9]+' | tr '\n' ' '; echo
echo "remote: $(remote_keys | wc -l) objects, $(rbytes) B; $(remote_keys | grep -c '^f8/.*bundles/') bundles"
for k in $(seq $K); do "$ZBIN" versions prune -store "$W/store" -bucket b -key "key$k" -keep-last 1 -apply >/dev/null 2>&1 || echo "prune key$k failed"; done
"$ZBIN" gc -store "$W/store" -apply -json 2>&1 | tr -d ' \n' | grep -oE '"packs_deleted":[0-9]+'; echo
sleep 2; "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json 2>&1 | tr -d ' \n' | grep -oE '"(live_objects|retired_sidecars_removed|kept_in_grace)":[0-9]+|"deleted":\[[^]]*\]' | sed 's/[0-9a-f]\{64\}/H/g' | tr '\n' ' '; echo
echo "after prune+gc+collect: live versions $K x $SIZE = $((K*SIZE)) B; remote: $(remote_keys | wc -l) objects, $(rbytes) B; sidecars live=$(ls "$W/store/tiers/cold/packs" | grep -c '\.remote$') retired=$(ls "$W/store/tiers/cold/packs" | grep -c 'remote-retired')"
start_local -maintenance all -maintenance-interval 0; s3 POST "http://127.0.0.1:$LPORT/_zeros3/v1/maintenance" $AK $SK -o /dev/null; sleep 3
grep 'maintenance pass:' "$W/local.log" | tr -d ' ' | grep -oE '"(candidate_packs|packs_written|packs_retired)":[0-9]+' | tr '\n' ' '; echo
for k in $(seq $K); do echo "key$k $(get_sha key$k)"; done >"$W/now.txt"; stop_local
echo "after online maintenance: remote $(remote_keys | wc -l) objects, $(rbytes) B"
stop_backend
