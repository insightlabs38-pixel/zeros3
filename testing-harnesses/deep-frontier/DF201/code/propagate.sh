#!/bin/bash
# propagate.sh BIN STORE DOMS WORK: a journal sector goes bad under a server; one maintenance pass later the store is lost. Do the domains still rebuild it?
B=$1; W=$4; rm -rf $W; mkdir $W; echo x > $W/x; cp -a $2 $W/st; cp -a $3 $W/dom
sed -i "s#$3/#$W/dom/#g" $W/st/PROTECT.json
$B protect init -store $W/st -adopt -allow-shared-device $(for d in a b c d; do echo -domain $W/dom/$d; done) >/dev/null || exit 1
$B serve -store $W/st -addr 127.0.0.1:18201 -maintenance gc -maintenance-interval 1s >$W/log 2>&1 & P=$!
sleep 2
mkdir $W/new; for i in $(seq 300); do echo new $i > $W/new/k$i; done
$B sync -endpoint http://127.0.0.1:18201 $W/new s3://src/new/ >/dev/null 2>$W/e || cat $W/e
sleep 3 # these commits are in a generation now
at=$(($(stat -c %s $W/st/journal/visibility.log)/512-20)); dd if=/dev/urandom of=$W/st/journal/visibility.log bs=512 seek=$at count=1 conv=notrunc status=none
$B sync -endpoint http://127.0.0.1:18201 $W/x s3://src/late >/dev/null 2>$W/e || cat $W/e
sleep 4; kill $P; wait $P 2>/dev/null
grep -iE 'damag|corrupt|protect' $W/log | head -5
$B verify -store $W/st 2>&1 | tail -1 | cut -c1-200
rm -rf $W/st; $B protect restore $(for d in a b c d; do echo -domain $W/dom/$d; done) $W/back 2>&1 | tail -1 | cut -c1-300; $B verify -store $W/back >/dev/null 2>&1; echo "restored store verifies: exit $?"
