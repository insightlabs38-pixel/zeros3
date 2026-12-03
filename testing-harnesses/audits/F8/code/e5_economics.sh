#!/usr/bin/env bash
# E5: operational economics of the remote tier through a metering proxy
# (code/faultproxy -meter): offload transfer, local stub/metadata footprint,
# disk-cache reuse across restart, online maintenance of partly dead stubs
# (download, re-offload, collect), and behaviour with the remote down.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f8lib.sh"
export RPORT=$PPORT
N=${N:-60} SIZE=${SIZE:-150000}
meter() { # meter LABEL: summarise and reset the proxy's METER lines
  awk -v L="$1" '/METER/ {m=$4; c[m]++; up[m]+=($7>0?$7:0); dn[m]+=$8} END {printf "%s:", L; for (k in c) printf " %s=%d (req %d B, resp %d B)", k, c[k], up[k], dn[k]; print ""}' "$W/proxy.log"; : >"$W/proxy.log"; }
cold() { local d="$W/store/tiers/cold/packs"; echo "cold dir: files=$(ls "$d" | wc -l) stubs=$(ls "$d" | grep -c '\.remote$') retired=$(ls "$d" | grep -c 'remote-retired') apparent=$(du -sb --apparent-size "$d" | cut -f1) B allocated=$(du -sB1 "$d" | cut -f1) B; remote-cache=$(du -sB1 "$W/store/remote-cache" 2>/dev/null | cut -f1) B; tmp=$(find "$W/store" -path '*tmp*' -type f | wc -l)"; }
start_proxy -meter
NO_OFFLOAD=1 "$HERE/setup_offloaded.sh" "$N" "$SIZE" >/dev/null 2>&1; : >"$W/proxy.log"
# small objects share one cold pack with their manifests, which never offloads;
# a cold repack writes ~1 MiB data packs (13-14 objects each) apart from the manifests
"$ZBIN" remote offload -store "$W/store" -json 2>&1 | grep -oE '"kept_metadata_packs": [0-9]+|"packs": [0-9]+' | tr '\n' ' '; echo "(dry run before repack)"
"$ZBIN" repack -store "$W/store" -tier cold -pack-size-mib 1 -recompress -apply -json 2>&1 | tr -d ' \n' | grep -oE '"(packs_written|bytes_written)":[0-9]+' | tr '\n' ' '; echo
echo "store: $N objects x $SIZE B = $((N*SIZE)) B logical"; cold
"$ZBIN" remote offload -store "$W/store" -apply -json >"$W/off1.json" 2>&1
tr -d ' \n' <"$W/off1.json" | grep -oE '"(kept_metadata_packs|packs|objects|bundles|pack_bytes|object_bytes|verify_bytes|stub_allocated_bytes|gets|get_bytes|puts|put_bytes|heads)":[0-9]+' | tr '\n' ' '; echo
meter "offload transfer"; cold
echo "--- read all, cold disk cache"; start_local; check_oracle "$W/bodies/oracle.txt"; stop_local; meter "first read"; cold
echo "--- read all after restart (disk cache kept)"; start_local; check_oracle "$W/bodies/oracle.txt"; stop_local; meter "restart read"
echo "--- read all after deleting remote-cache/"; rm -rf "$W/store/remote-cache"; start_local; check_oracle "$W/bodies/oracle.txt"; stop_local; meter "no-cache read"
echo "--- delete 70% of objects, online maintenance all (remote-cache/ emptied first)"
rm -rf "$W/store/remote-cache"; : >"$W/local.log"
start_local -maintenance all -maintenance-interval 0 -maintenance-keep-versions 0
awk 'NR%10<7' "$W/bodies/oracle.txt" | while read -r k h; do del_obj "$k"; done   # 70% spread over every pack
awk 'NR%10>=7' "$W/bodies/oracle.txt" >"$W/survivors.txt"
for i in 1 2 3; do s3 POST "http://127.0.0.1:$LPORT/_zeros3/v1/maintenance" $AK $SK -o /dev/null; for _ in $(seq 120); do st=$(s3 GET "http://127.0.0.1:$LPORT/_zeros3/v1/maintenance" $AK $SK); echo "$st" | grep -q '"running":false' && break; sleep 0.5; done; done
grep 'maintenance pass:' "$W/local.log" | while read -r l; do echo "$l" | tr -d ' ' | grep -oE '"(pass|candidate_packs|rewrite_source_bytes|dead_source_bytes|packs_written|bytes_written|packs_retired|pack_bytes_reclaimed|records_copied|error|damage)":("[^"]*"|[0-9]+)' | tr '\n' ' '; echo; done
check_oracle "$W/survivors.txt"; stop_local; meter "maintenance"; cold
echo "--- re-offload and collect"
"$ZBIN" remote offload -store "$W/store" -apply -json 2>&1 | grep -oE '"(packs|objects)":[0-9]+' | tr '\n' ' '; echo; meter "re-offload"
sleep 2; "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json 2>&1 | tr -d ' \n' | grep -oE '"(live_objects|kept_in_grace|retired_sidecars_removed)":[0-9]+|"deleted":\[[^]]*\]' | sed 's/"deleted":\[\([^]]*\)\]/deleted=\1/' | awk -F, '{print}' | sed 's/packs\/[0-9a-f]*\.pack/P/g; s/bundles\/[0-9a-f]*\.zrb/B/g' | tr '\n' ' '; echo; meter "collect"; cold
echo "remote objects: $(remote_keys | wc -l)"
start_local; check_oracle "$W/survivors.txt"; stop_local; : >"$W/proxy.log"
echo "--- remote down (backend stopped; proxy answers 502)"
stop_backend; rm -rf "$W/store/remote-cache"
start_local -maintenance all -maintenance-interval 0 -maintenance-keep-versions 0
k=$(head -1 "$W/survivors.txt" | cut -d' ' -f1)
t0=$(date +%s.%N); code=$(s3 GET "http://127.0.0.1:$LPORT/b/$k" $AK $SK -o /dev/null -w '%{http_code}' 2>/dev/null); t1=$(date +%s.%N)
echo "GET offloaded $k with remote down: http $code in $(echo "$t1 - $t0" | bc) s"
s3 PUT "http://127.0.0.1:$LPORT/b/hot-new" $AK $SK --data-binary 'fresh write while remote down' -o /dev/null && echo "PUT hot-new ok"; echo "GET hot-new: $(s3 GET "http://127.0.0.1:$LPORT/b/hot-new" $AK $SK)"
s3 POST "http://127.0.0.1:$LPORT/_zeros3/v1/maintenance" $AK $SK -o /dev/null; sleep 3
s3 GET "http://127.0.0.1:$LPORT/_zeros3/v1/maintenance" $AK $SK | tr -d ' \n' | grep -oE '"(running|passes)":[a-z0-9]+|"error":"[^"]{0,160}' | tr '\n' ' '; echo
stop_local; meter "remote down"; grep -c . "$W/local.log" >/dev/null; tail -3 "$W/local.log" | cut -c1-200
echo "--- missing credentials (remote up)"
start_backend; rm -rf "$W/store/remote-cache"
( unset ZEROS3_REMOTE_ACCESS_KEY_ID ZEROS3_REMOTE_SECRET_ACCESS_KEY; start_local )
t0=$(date +%s.%N); code=$(s3 GET "http://127.0.0.1:$LPORT/b/$k" $AK $SK -o /dev/null -w '%{http_code}' 2>/dev/null); t1=$(date +%s.%N)
echo "GET offloaded $k without remote credentials: http $code in $(echo "$t1 - $t0" | bc) s"
stop_local; tail -2 "$W/local.log" | cut -c1-200
stop_proxy; stop_backend
