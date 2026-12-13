#!/usr/bin/env bash
# repl.sh TAG TREE RTT MBIT [replicate flags...]: namespace replication lane.
# Source A bucket b/r holds TREE (ordinary PUTs, unshaped); replicate to B c/r
# fresh, identical, after a 1% and a 5% change (changed objects re-PUT on A).
# Every step's destination is compared with the source by s3tool cmp.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
TAG=$1 TREE=$2 RTT=$3 MBIT=$4; shift 4
R="$ZB replicate -recursive -from http://127.0.0.1:$APX -to http://127.0.0.1:$BPX -from-access-key $AK -from-secret-key $SK -to-access-key $BK -to-secret-key $BSK -region $REG $*"
fresh; rm -rf "$W/tree"; cp -a "$TREE" "$W/tree"
sa put "$W/tree" b r >/dev/null
cmpab() { sa cmp b r/ http://127.0.0.1:$BP $BK $BSK c r/ >"$W/cmp.out" 2>"$W/cmp.err" || { echo "CMP FAIL $1" >&2; head -3 "$W/cmp.err" >&2; }; }
step $TAG-fresh $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab fresh
step $TAG-ident $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab ident
"$T/s3tool" mutate "$W/tree" 1 11 "$W/changed.txt" >/dev/null; sa put "$W/tree" b r "$W/changed.txt" >/dev/null
step $TAG-c1 $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab c1
"$T/s3tool" mutate "$W/tree" 5 12 "$W/changed.txt" >/dev/null; sa put "$W/tree" b r "$W/changed.txt" >/dev/null
step $TAG-c5 $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab c5
