#!/bin/bash
# Same signed loopback requests per group. A duplicates the control,
# B the trial. Off/on are separately started copies of ESI by default.
# Pass the uninstrumented pin and ES instead for a native comparison.
set -euo pipefail
unset ZEROS3_INGEST_ABLATE ZEROS3_G1_RETIRE_ALL ZEROS3_PIPE_WORKERS PROFILE DUPLEX GOMAXPROCS
case "$3" in
 single) export PAYLOAD=fresh UPLOAD=8/1/17;;
 burst) export PAYLOAD=fresh UPLOAD=4/4/36;;
 repeat) export PAYLOAD=repeat UPLOAD=8/3/27;;
 mixed) export PAYLOAD=mixed UPLOAD=4/2/33;;
 held) export PAYLOAD=source UPLOAD=3/3/45;;
 *) exit 2;;
esac
order='C T A B B A T C'
if [[ $3 == single ]];then order='C T A B T B C A B A T C A C B T';fi
i=0
for arm in $order;do
 i=$((i+1))
 if ((i<=${SKIP_DONE:-0}));then continue;fi
 [[ $(df -B1 --output=avail "$TMPDIR"|tail -1) -gt 300000000 ]]
 bin=$1
 export DUPLEX=off
 if [[ $arm == T || $arm == B ]];then bin=$2; export DUPLEX=on;fi
 [[ $("$bin" -test.list '^TestAstraUpload$') == TestAstraUpload ]]
 echo "arm=$arm set=$3 schedule=$DUPLEX"
 python3 "$(dirname "$0")/noise.py" "$bin" -test.run '^TestAstraUpload$'
done
