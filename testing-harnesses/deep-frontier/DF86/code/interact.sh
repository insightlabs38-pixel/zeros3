#!/usr/bin/env bash
# interact.sh: DF86/DF87 interaction check on the integrated binary ZB. A
# windowed directory sync into A (fresh, then a 5% edit), overlapped
# namespace replication A->B (fresh, then after the edit), each checked by
# s3tool; then both stores stop and `zeros3 verify -deep` (DF87's pass) and
# plain verify must report them healthy. Prints one line per check.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
TREE=${1:?tree}
fresh; rm -rf "$W/tree"; cp -a "$TREE" "$W/tree"; find "$W/tree" -type l -delete
S="$ZB sync -endpoint http://127.0.0.1:$APX -access-key $AK -secret-key $SK -region $REG"
R="$ZB replicate -recursive -from http://127.0.0.1:$APX -to http://127.0.0.1:$BPX -from-access-key $AK -from-secret-key $SK -to-access-key $BK -to-secret-key $BSK -region $REG"
ok() { local l=$1; shift; if "$@" >"$W/ix.out" 2>&1; then echo "ok   $l"; else echo "FAIL $l"; tail -3 "$W/ix.out"; fi; }
for round in 1 2; do
  [ $round = 2 ] && "$T/s3tool" mutate "$W/tree" 5 13 >/dev/null
  ok "round $round: directory sync" $S "$W/tree" s3://b/s/
  ok "round $round: source matches tree" sa check "$W/tree" b s
  ok "round $round: replicate -recursive" $R s3://b/s/ s3://c/s/
  ok "round $round: replica matches source" sa cmp b s/ http://127.0.0.1:$BP $BK $BSK c s/
done
stop_all
for s in a b; do ok "verify store $s" "$ZB" verify -store "$W/$s"; ok "verify -deep store $s" "$ZB" verify -deep -store "$W/$s"; done
