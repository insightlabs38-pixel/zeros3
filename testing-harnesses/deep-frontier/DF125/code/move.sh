#!/bin/bash
# move.sh STORE OUT ARM...: one snapshot of STORE exported as a portable bundle, imported into an empty store and deep
# verified, per engine, page cache dropped before each step. Prints one JSON row per arm (seconds, CPU s, max RSS KiB).
: "${S:?scratch directory}"; ST=$1 O=$2; shift 2; W=$S/w/move; mkdir -p $W; M=$W/master
if [ ! -f $W/snap ]; then
  cp -a $ST $M; $S/bin/zeros3-df124 serve -store $M -addr 127.0.0.1:19881 -access-key panel -secret-key panelpanel > $W/serve.log 2>&1 & p=$!
  sleep 2; bk=$(ls $W >/dev/null; echo ${BUCKET:-df125})
  $S/bin/zeros3-df124 snapshot create -endpoint http://127.0.0.1:19881 -access-key panel -secret-key panelpanel -json s3://$bk > $W/snap.json || { cat $W/serve.log | tail -3; kill $p; exit 1; }
  kill $p; wait $p; python3 -Ic 'import json,sys;d=json.load(open(sys.argv[1]));print(d.get("id") or d.get("snapshot_id") or d)' $W/snap.json > $W/snap
fi
id=$(cat $W/snap); step(){ sync; echo 3 > /proc/sys/vm/drop_caches; python3 -I $S/tm.py $W/t "$@" > $W/log 2>&1 || { echo "FAIL $*"; tail -3 $W/log; exit 1; }; cat $W/t; }
for a in "$@"; do B=$S/bin/zeros3-$a; rm -rf $W/dst $W/b.zs3b
 e=$(step $B bundle export -store $M -snapshot $id -out $W/b.zs3b) || { echo "$e"; exit 1; }
 i=$(step $B bundle import -store $W/dst -in $W/b.zs3b) || { echo "$i"; exit 1; }
 v=$(step $B verify -deep -store $W/dst) || { echo "$v"; exit 1; }
 vs=$(step $B verify -deep -store $M) || { echo "$vs"; exit 1; }
 echo "{\"arm\":\"$a\",\"bundle\":$(stat -c %s $W/b.zs3b),\"src\":$(du -s -B1 $M | cut -f1),\"dst\":$(du -s -B1 $W/dst | cut -f1),\"export\":$e,\"import\":$i,\"verify_import\":$v,\"verify_source\":$vs}" | tee -a $O
done
