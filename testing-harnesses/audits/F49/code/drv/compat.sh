#!/bin/bash
# F49 compatibility receipt: a store written with appends (candidate) read by the pin binary; bundle round trip.
set -u
C=/home/user/f49bin/zeros3-cand; P=/home/user/f49bin/zeros3-pin; CL=/home/user/f49bin/f49client
W=/home/user/f49work/compat; rm -rf $W; mkdir -p $W
K="-access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01 -region us-east-1"
SPEC=/home/user/f49spec/dev-logs.json
serve() { $1 serve -store $2 -addr 127.0.0.1:9102 $K > $W/serve.log 2>&1 & echo $! > $W/pid; sleep 1; }
stop() { kill $(cat $W/pid); wait $(cat $W/pid) 2>/dev/null; sleep 0.5; }
echo "== candidate writes appended segments (dev-logs, 16 lines per append)"
serve $C $W/s
$CL -endpoint http://127.0.0.1:9102 -spec $SPEC -arm append -batch 16 -mode ingest | head -c 200; echo
AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01 $C snapshot create -endpoint http://127.0.0.1:9102 $K -json s3://f49 > $W/snap.json; cat $W/snap.json | head -c 300; echo
SNAP=$(python3 -I -c "import json;print(json.load(open('$W/snap.json'))['snapshot_id'])")
stop
echo "== pin binary: verify -deep on the unsettled candidate store"; $P verify -store $W/s -deep > $W/pin-verify.txt 2>&1; echo "rc=$?"; tail -3 $W/pin-verify.txt
echo "== pin binary serves it: exact ordered restore"
serve $P $W/s; $CL -endpoint http://127.0.0.1:9102 -spec $SPEC -mode restore | head -c 300; echo; stop
echo "== candidate bundle export of the snapshot, pin import into an empty store, pin verify -deep"
$C bundle export -store $W/s -snapshot $SNAP -out $W/b.zs3b -json | head -c 300; echo
$P bundle import -store $W/s2 -in $W/b.zs3b -json | head -c 300; echo
$P verify -store $W/s2 -deep > $W/pin-verify2.txt 2>&1; echo "rc=$?"; tail -2 $W/pin-verify2.txt
echo "== pin binary restores the snapshot into a bucket on the imported store; the client reads it exactly"
serve $P $W/s2
$CL -endpoint http://127.0.0.1:9102 -spec /home/user/f49spec/empty.json -mode ingest > /dev/null  # creates the destination bucket
AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01 $P snapshot restore -endpoint http://127.0.0.1:9102 $K $SNAP s3://f49 > $W/restore.txt 2>&1; echo "rc=$?"; tail -2 $W/restore.txt
$CL -endpoint http://127.0.0.1:9102 -spec $SPEC -mode restore | head -c 300; echo; stop
echo "== settle the candidate store offline with the pin binary, then the candidate serves it exactly"
$P gc -store $W/s -apply > /dev/null; $P compact -store $W/s > /dev/null; $P repack -store $W/s -apply -recompress > /dev/null; $P verify -store $W/s -deep > $W/pin-verify3.txt 2>&1; echo "pin settle + verify rc=$?"
serve $C $W/s; $CL -endpoint http://127.0.0.1:9102 -spec $SPEC -mode restore | head -c 300; echo; stop
