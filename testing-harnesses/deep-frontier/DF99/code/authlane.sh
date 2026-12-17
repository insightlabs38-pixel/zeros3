#!/usr/bin/env bash
# authlane.sh TAG CACHE RTT MBIT: recursive authority replication between two real signed `zeros3 serve`
# processes behind the DF80 shaper (lab.sh). CACHE (from authprep.sh) holds store A (tree V1 then V2 over
# it in b/r, migrated to authority: V2 deltas of V1) and store B1 (V1 in c/r, migrated). Lanes: fresh (B
# empty) and its rerun, then B = B1 and the V1->V2 update and an identical rerun, all shaped. Every step's
# destination is compared with the source by s3tool cmp (keys, sizes, SHA-256, content type, metadata).
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
TAG=$1 CACHE=$2 RTT=$3 MBIT=$4
R="$ZB replicate -recursive ${AUTHFLAG--authority-closure} -from http://127.0.0.1:$APX -to http://127.0.0.1:$BPX -from-access-key $AK -from-secret-key $SK -to-access-key $BK -to-secret-key $BSK -region $REG"
cmpab() { sa cmp b r/ http://127.0.0.1:$BP $BK $BSK c r/ >"$W/cmp.out" 2>"$W/cmp.err" && echo "{\"cmp\":\"$1 ok\"}" || { echo "CMP FAIL $1" >&2; head -3 "$W/cmp.err" >&2; }; }
stop_all; rm -rf "$W/a" "$W/b" "$W"/pa.jsonl "$W"/pb.jsonl
cp -a "$CACHE/a" "$W/a"
start_srv a $AP $AK $SK; start_srv b $BP $BK $BSK; start_px pa $APX $ACT $AP; start_px pb $BPX $BCT $BP
sb mkbucket c >/dev/null; nets idle 0 0
step $TAG-fresh $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab fresh
step $TAG-freshrerun $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab freshrerun
stopp b; rm -rf "$W/b"; cp -a "$CACHE/b1" "$W/b"; start_srv b $BP $BK $BSK
step $TAG-update $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab update
step $TAG-rerun $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab rerun
stop_all
