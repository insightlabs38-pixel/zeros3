#!/bin/bash
# twoserve.sh BIN: two servers of one store directory, concurrent PUTs through both
BIN=$1; D=$(mktemp -d)/s; export AWS=minioadmin:minioadmin
C="curl -s -o /dev/null -w %{http_code}\n --aws-sigv4 aws:amz:us-east-1:s3 --user test:testsecret"
ENVV="env ZEROS3_ACCESS_KEY=test ZEROS3_SECRET_KEY=testsecret"
$ENVV $BIN serve -store $D -addr 127.0.0.1:9801 -access-key test -secret-key testsecret >$D.1.log 2>&1 & P1=$!
sleep 0.6
$C -X PUT http://127.0.0.1:9801/bkt
$ENVV $BIN serve -store $D -addr 127.0.0.1:9802 -access-key test -secret-key testsecret >$D.2.log 2>&1 & P2=$!
sleep 0.6
for p in 9801 9802; do (for i in $(seq 40); do $C -X PUT --data-binary "body $p $i" http://127.0.0.1:$p/bkt/k$p-$i; done | sort | uniq -c | sed "s/^/$p /") & W="$W $!"; done; wait $W
kill $P1 $P2 2>/dev/null; wait $P1 $P2 2>/dev/null
echo "server 2 log:"; tail -2 $D.2.log | cut -c1-250
$BIN verify -store $D 2>&1 | head -6 | cut -c1-300
