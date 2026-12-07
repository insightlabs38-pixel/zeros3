#!/usr/bin/env bash
# F24-001 severity check: with history pruning configured (-maintenance-keep-versions 0), does
# DELETE ?versionId=<historical id> become a permanent loss of the current object after one pass?
# usage: ZBIN=... W=... vid24_prune.sh   (prints a receipt; exits 0)
set -u
. "$(dirname "$0")/f24lib.sh"
rm -rf "$W/store"
start_serve "$W/store" -maintenance gc -maintenance-keep-versions 0 -maintenance-interval 1s || exit 2
printf 'version-one-%.0s' $(seq 100) >"$W/v1"; printf 'version-two-%.0s' $(seq 120) >"$W/v2"
c24 mkbucket -b vb
c24 raw -m PUT -p /vb/obj -body "$W/v1" | head -1
c24 raw -m PUT -p /vb/obj -body "$W/v2" | head -1
c24 raw -m PUT -p /vb/other -body "$W/v1" | head -1
sleep 3
echo "--- versions before (pruning to 0 keeps only the current row)"
"$ZBIN" versions -store "$W/store" -bucket vb -key obj -json 2>&1 | head -c 600; echo
OLD=nonexistent-0000
echo "--- DELETE ?versionId=$OLD (an id the store never issued)"; c24 raw -m DELETE -p /vb/obj -q "versionId=$OLD" | head -1
echo "--- GET current right after"; c24 raw -m GET -p /vb/obj | head -1
c24 raw -m PUT -p /vb/other -body "$W/v2" | head -1   # a change, so a scheduled pass is due
sleep 4
echo "--- versions after the next passes"
"$ZBIN" versions -store "$W/store" -bucket vb -key obj -json 2>&1 | head -c 600; echo
echo "--- GET after the passes"; c24 raw -m GET -p /vb/obj | head -1
grep -c 'maintenance pass:' "$W/serve.log" | sed 's/^/maintenance passes logged: /'
stop_serve
echo "--- restore attempt with the server stopped"
"$ZBIN" versions -store "$W/store" -bucket vb -key obj 2>&1 | head -5
