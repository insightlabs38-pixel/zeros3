#!/bin/bash
# DF143 compatibility: OLD and NEW are engine binaries, W a scratch directory.
set -u
OLD=$1 NEW=$2 W=$3; P=9177; S=$W/store; rm -rf "$S"; mkdir -p "$W"
export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
start() { "$1" serve -store "$S" -addr 127.0.0.1:$P -access-key $AWS_ACCESS_KEY_ID -secret-key $AWS_SECRET_ACCESS_KEY -region us-east-1 2>>"$W/serve.log" >/dev/null & PID=$!
  for _ in $(seq 100); do (exec 3<>/dev/tcp/127.0.0.1/$P) 2>/dev/null && return; sleep 0.05; done; echo "server did not start"; exit 1; }
stop() { kill $PID; wait $PID 2>/dev/null; }
sig=(--aws-sigv4 aws:amz:us-east-1:s3 --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY")
get() { curl -s --noproxy '*' "${sig[@]}" "http://127.0.0.1:$P/b/$1" | sha256sum | cut -c1-16; }
E="-endpoint http://127.0.0.1:$P"
head -c 3000000 /dev/urandom | base64 >"$W/in"; want=$(sha256sum <"$W/in" | cut -c1-16)
start "$NEW"; curl -s --noproxy '*' "${sig[@]}" -X PUT "http://127.0.0.1:$P/b"
"$NEW" append $E -batch-bytes 7000 "$W/in" s3://b/log; echo "new writes, new reads: $([ "$(get log)" = "$want" ] && echo same)"
stop
"$OLD" verify -store "$S" -deep >/dev/null; echo "old verify -deep rc $?"
start "$OLD"; echo "old server reads it: $([ "$(get log)" = "$want" ] && echo same)"
"$NEW" append $E "$W/in" s3://b/log; echo "new client on old server: rc $?"
echo "native path on old server:"; curl -s --noproxy '*' "${sig[@]}" -w ' HTTP %{http_code}\n' -H 'x-amz-write-offset-bytes: 1' -X PUT --data-binary x "http://127.0.0.1:$P/_zeros3/v1/append?bucket=b&key=log"
echo "object after both: $([ "$(get log)" = "$want" ] && echo unchanged)"
echo "S3 header on old server:"; curl -s --noproxy '*' "${sig[@]}" -w ' HTTP %{http_code}\n' -H 'x-amz-write-offset-bytes: 1' -X PUT --data-binary x "http://127.0.0.1:$P/b/scratch"
stop
for c in "gc -apply" compact "repack -apply -recompress"; do "$OLD" ${c%% *} -store "$S" $(echo "$c" | cut -s -d' ' -f2-) >/dev/null; echo "old $c rc $?"; done
"$OLD" verify -store "$S" -deep >/dev/null; echo "old verify -deep after maintenance rc $?"
start "$NEW"; "$NEW" append $E "$W/in" s3://b/log; cat "$W/in" "$W/in" >"$W/two"
echo "new appends to the store old maintained: $([ "$(get log)" = "$(sha256sum <"$W/two" | cut -c1-16)" ] && echo same)"; stop
"$NEW" verify -store "$S" -deep >/dev/null; echo "new verify -deep rc $?"
