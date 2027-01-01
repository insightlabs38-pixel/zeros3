set -eu
# real.sh WORK TABLE, from the repository root: WORK/z244 a build, WORK/lab/in what prep.py made
SP=$1; d=$2; Z=$SP/z244; W=$SP/lab/w/$d; rm -rf $W; mkdir -p $W
id=$($Z typed create -store $W/S $SP/lab/in/$d.schema.json | python3 -c 'import json,sys;print(json.load(sys.stdin)["id"])')
t0=$(date +%s.%N); $Z typed load -store $W/S $id $SP/lab/in/$d.jsonl > $W/load.json; t1=$(date +%s.%N)
$Z records export -store $W/S $id -out $W/x.zrx
g=$($Z records show -store $W/S $id | python3 -c 'import json,sys;print(json.load(sys.stdin)["root"]["generation"])')
$Z typed scan -store $W/S $id > $W/scan.jsonl
echo "$d: load $(python3 -c "print(round($t1-$t0,1))") s, $(wc -l < $W/scan.jsonl) rows, export $(stat -c %s $W/x.zrx) bytes"
python3 -I testing-harnesses/deep-frontier/DF244/code/ztr.py check $W/x.zrx $g=$W/scan.jsonl | tail -1
