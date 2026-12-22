#!/bin/bash
# mkbundle.sh DIR PORT: DIR -> $S/<name>.zs3b and .snap
S=/tmp/claude-0/s/322026759985/scratchpad; Z=$S/z-base; N=$(basename $1); P=$2; rm -rf $S/w/src-$N
$Z serve -store $S/w/src-$N -addr 127.0.0.1:$P -access-key k -secret-key kkkkkkkk >$S/w/src-$N.log 2>&1 & p=$!
sleep 1; python3 $S/mkb.py $P b; $Z sync -endpoint http://127.0.0.1:$P -access-key k -secret-key kkkkkkkk $1 s3://b/ | tail -1
$Z snapshot create -endpoint http://127.0.0.1:$P -access-key k -secret-key kkkkkkkk -json s3://b > $S/$N.json; grep -o '"snapshot_id": *"[^"]*"' $S/$N.json | cut -d'"' -f4 > $S/$N.snap
kill $p; wait $p; $Z bundle export -store $S/w/src-$N -snapshot $(cat $S/$N.snap) -out $S/$N.zs3b | tail -1; ls -la $S/$N.zs3b
