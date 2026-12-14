#!/usr/bin/env bash
# authlane.sh TAG V1 V2 RTT MBIT: recursive authority replication between two real signed `zeros3 serve`
# processes behind the DF80 shaper (lab.sh). A b/r holds tree V1, then V2 over it, migrated to authority
# (V2 deltas of V1). Lanes: fresh (B empty), then B is reset to V1 as authority (replicated unshaped and
# migrated on B) and the V1->V2 update and an identical rerun are shaped. Every step's destination is
# compared with the source by s3tool cmp (keys, sizes, SHA-256, content type, metadata).
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
TAG=$1 V1=$2 V2=$3 RTT=$4 MBIT=$5
R="$ZB replicate -recursive -authority-closure -from http://127.0.0.1:$APX -to http://127.0.0.1:$BPX -from-access-key $AK -from-secret-key $SK -to-access-key $BK -to-secret-key $BSK -region $REG"
tree() { rm -rf "$W/$1"; mkdir -p "$W/$1"; (cd "$2" && find . -type f -not -path '*/__pycache__/*' -not -path '*-packages/*' -not -path '*/test/*' -not -path '*/tests/*' -size -2M -print0 | tar --null -cf - -T -) | (cd "$W/$1" && tar xf -); }
migrate() { stopp $1; "$ZB" authority migrate -store "$W/$1" -apply -bucket $2 -min-saving 0.05 >"$W/mig-$1.json" 2>>"$W/mig-$1.log"; }
cmpab() { sa cmp b r/ http://127.0.0.1:$BP $BK $BSK c r/ >"$W/cmp.out" 2>"$W/cmp.err" && echo "{\"cmp\":\"$1 ok\"}" || { echo "CMP FAIL $1" >&2; head -3 "$W/cmp.err" >&2; }; }
fresh
tree t1 "$V1"; tree t2 "$V2"
sa put "$W/t1" b r >/dev/null; sa put "$W/t2" b r >/dev/null
migrate a b; restart_srv
# fresh: B empty
step $TAG-fresh $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab fresh
step $TAG-freshrerun $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab freshrerun
# update: B holds V1 as authority
stopp b; rm -rf "$W/b"; start_srv b $BP $BK $BSK; sb mkbucket c >/dev/null
"$T/s3tool" -endpoint http://127.0.0.1:$BP -ak $BK -sk $BSK put "$W/t1" c r >/dev/null
migrate b c; restart_srv
step $TAG-update $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab update
step $TAG-rerun $RTT $MBIT -- $R s3://b/r/ s3://c/r/; cmpab rerun
stop_all
