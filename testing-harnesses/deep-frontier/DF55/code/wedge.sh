#!/usr/bin/env bash
# DF55 F24-003: fill a small filesystem with the free-space floor off, then try to delete and reclaim.
set -u; . "$LIB"; ST=$MNT/store; rm -rf "$ST"; : >"$W/serve.log"
start_serve "$ST" -reserve-free-mib 0 -maintenance gc -maintenance-interval 1s ${SARGS:-} || exit 2
c24 mkbucket -b b >/dev/null
:
n=0; for i in $(seq 700); do head -c 65536 /dev/urandom >"$W/o"; r=$(c24 raw -m PUT -p /b/o$i -body "$W/o" | head -1); case $r in status=200*) n=$((n+1));; *) echo "PUT $i: $r"; break;; esac; done
echo "stored $n; free $(df -B1 --output=avail $MNT | tail -1)"
ok=0; for i in $(seq 1 $n); do r=$(c24 raw -m DELETE -p /b/o$i | head -1); case $r in status=204*) ok=$((ok+1));; *) [ $i -le 3 ] && echo "DELETE $i: $r";; esac; done
echo "deleted $ok of $n"; sleep 4
echo "free after passes $(df -B1 --output=avail $MNT | tail -1)"
head -c 65536 /dev/urandom >"$W/o"; r=$(c24 raw -m PUT -p /b/after -body "$W/o" | head -1); echo "PUT after: $r"
stop_serve
"$ZBIN" gc -store "$ST" -apply >/dev/null 2>"$W/gc.err"; echo "offline gc rc=$? $(tail -1 $W/gc.err | cut -c1-150)"
echo "free after gc $(df -B1 --output=avail $MNT | tail -1)"
