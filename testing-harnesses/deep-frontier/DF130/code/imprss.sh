#!/bin/bash
# imprss.sh BUNDLE BIN...: peak resident memory (VmHWM, sampled every 5 ms) and wall time of an import into a new store
B=$1; shift; : "${S:?scratch directory}"
for z in "$@"; do for r in 1 2 3; do
 D=$S/w/rss; rm -rf "${D:?}"; sync; t0=$(date +%s%N); $z bundle import -store $D -in $B > /dev/null & p=$!; m=0
 while [ -r /proc/$p/status ]; do v=$(awk '/VmHWM/{print $2}' /proc/$p/status 2>/dev/null); [ "${v:-0}" -gt $m ] && m=$v; sleep .005; kill -0 $p 2>/dev/null || break; done; wait $p
 echo "$(basename $z) $((m/1000)) MB $(( ($(date +%s%N)-t0)/1000000 )) ms"; rm -rf "${D:?}"
done; done
