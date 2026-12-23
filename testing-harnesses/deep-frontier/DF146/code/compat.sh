#!/bin/bash
# DF146 compatibility: OLD (the pin) and NEW are engine binaries, W a scratch directory.
set -u
OLD=$1 NEW=$2 W=$3; P=9178; S=$W/store; rm -rf "$S"; mkdir -p "$W"
export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
start() { "$1" serve -store "$S" -addr 127.0.0.1:$P -access-key $AWS_ACCESS_KEY_ID -secret-key $AWS_SECRET_ACCESS_KEY -region us-east-1 2>>"$W/serve.log" >/dev/null & PID=$!
  for _ in $(seq 100); do (exec 3<>/dev/tcp/127.0.0.1/$P) 2>/dev/null && return; sleep 0.05; done; echo "server did not start"; exit 1; }
stop() { kill ${1:-} $PID; wait $PID 2>/dev/null; }
E="-endpoint http://127.0.0.1:$P"
req() { curl -s --noproxy '*' --aws-sigv4 aws:amz:us-east-1:s3 --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY" -D "$W/h" -o "$W/b" "$@"; tr -d '\r' <"$W/h" | awk 'NR==1{c=$2} tolower($1)=="x-zeros3-operation:"{o=$2} END{print c, o}'; }
put() { req -H "x-zeros3-operation-id: $1" -X PUT --data-binary "$3" "http://127.0.0.1:$P/b/$2"; }
A=$("$NEW" operation new) B=$("$NEW" operation new) C=$("$NEW" operation new) D=$("$NEW" operation new) F=$("$NEW" operation new)
start "$NEW"; req -X PUT "http://127.0.0.1:$P/b" >/dev/null
echo "new server, first: $(put $A k one)"; stop -9
start "$NEW"; echo "killed, restarted, again: $(put $A k one)"; echo "another body: $(put $A k two)"; stop
"$OLD" verify -store "$S" -deep >/dev/null; echo "old verify -deep rc $?"
start "$OLD"; echo "old server ignores the ID: $(put $B old one)"
echo "old server overwrites the new one's object: $(put $B k three)"
"$NEW" operation status $E s3://b/k $A; echo "status against the old server rc $?"
head -c 300000 /dev/urandom >"$W/f"; "$NEW" sync $E -operation-id $C "$W/f" s3://b/f; echo "sync -operation-id against the old server rc $?"
"$NEW" sync $E "$W/f" s3://b/f >/dev/null; echo "plain sync against the old server rc $?"
"$NEW" append $E -operation-id $D "$W/f" s3://b/log; echo "append -operation-id against the old server rc $?"
"$NEW" snapshot create $E -retry-id $D s3://b; echo "snapshot -retry-id against the old server rc $?"
stop
for c in "gc -apply" compact "repack -apply -recompress"; do "$OLD" ${c%% *} -store "$S" $(echo "$c" | cut -s -d' ' -f2-) >/dev/null; echo "old $c rc $?"; done
start "$NEW"; echo "new again, after the old server's overwrite and maintenance: $(put $A k one)"; req "http://127.0.0.1:$P/b/k" >/dev/null; echo "object: $(cat "$W/b")"
"$NEW" sync $E -operation-id $C "$W/f" s3://b/g | tail -1; "$NEW" sync $E -operation-id $C "$W/f" s3://b/g | tail -1; echo "sync twice rc $?"
"$NEW" append $E -operation-id $D -batch-bytes 50000 "$W/f" s3://b/log; "$NEW" append $E -operation-id $D -batch-bytes 50000 "$W/f" s3://b/log; echo "append twice rc $?"
req "http://127.0.0.1:$P/b/log" >/dev/null; cmp "$W/b" "$W/f" && echo "log holds the input once"
"$NEW" operation status $E s3://b/k $A; "$NEW" operation status $E s3://b/k $F
"$NEW" snapshot create $E -retry-id $F s3://b; "$NEW" snapshot create $E -retry-id $F s3://b; "$NEW" snapshot list $E
stop; "$NEW" verify -store "$S" -deep >/dev/null; echo "new verify -deep rc $?"; "$OLD" verify -store "$S" -deep >/dev/null; echo "old verify -deep rc $?"
