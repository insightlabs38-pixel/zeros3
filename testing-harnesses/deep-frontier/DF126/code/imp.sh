#!/bin/bash
# imp.sh BIN NAME PORT SECS INTERVAL EXTRA...: import b.zs3b into a new store, restore, serve, sample allocation
S=${S:?a scratch directory holding the bundles, mkb.py and the binaries}; B=$1 N=$2 P=$3 SECS=$4 IV=$5; shift 5
X=${BUN:-b}; [ $X = b ] && SN=$S/snap || SN=$S/$X.snap
D=$S/w/$N; rm -rf $D; mkdir -p $S/w
$B bundle import -store $D -in $S/$X.zs3b >/dev/null || exit 1
[ -n "$AGE" ] && find $D/chunks -type f -exec touch -d "2 days ago" {} +
$B serve -store $D -addr 127.0.0.1:$P -access-key k -secret-key kkkkkkkk -maintenance all -maintenance-interval $IV "$@" > $S/w/$N.log 2>&1 & p=$!
sleep 1; f0=$(python3 -c "import json;d=json.load(open('$D/FORMAT.json'));print(d['store_format_version'])")
if [ -z "$NORESTORE" ]; then
 python3 $S/mkb.py $P live; $B snapshot restore -endpoint http://127.0.0.1:$P -access-key k -secret-key kkkkkkkk $(cat $SN) s3://live >/dev/null || echo FAIL
fi
f1=$(python3 -c "import json;d=json.load(open('$D/FORMAT.json'));print(d['store_format_version'])")
a0=$(du -s -B1000000 $D | cut -f1); echo -n "$N fmt $f0->$f1 start ${a0}MB:"
for i in 1 2 3 4 5; do sleep $((SECS/5)); echo -n " $(du -s -B1000000 $D | cut -f1)"; done
echo " cpu $(awk '{print ($14+$15)/100}' /proc/$p/stat) fmt $(python3 -c "import json;d=json.load(open('$D/FORMAT.json'));print(d['store_format_version'])") passes $(grep -c 'maintenance pass:' $S/w/$N.log)"
kill $p; wait $p
