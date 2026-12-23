#!/bin/bash
# DF144 compatibility: OLD and NEW are engine binaries, W a scratch directory. Needs curl with SigV4.
set -u
OLD=$1 NEW=$2 W=$3; P=9178; rm -rf "$W"; mkdir -p "$W"
export AWS_ACCESS_KEY_ID=AKIAZEROS3EXAMPLE01 AWS_SECRET_ACCESS_KEY=zeros3exampleSecretKeyForM1TestingOnly01
start() { "$1" serve -store "$2" -addr 127.0.0.1:$P -access-key $AWS_ACCESS_KEY_ID -secret-key $AWS_SECRET_ACCESS_KEY -region us-east-1 2>>"$W/serve.log" >/dev/null & PID=$!
  for _ in $(seq 100); do (exec 3<>/dev/tcp/127.0.0.1/$P) 2>/dev/null && return; sleep 0.05; done; echo "server did not start"; exit 1; }
stop() { kill $PID; wait $PID 2>/dev/null; }
sig=(--aws-sigv4 aws:amz:us-east-1:s3 --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY")
E="-endpoint http://127.0.0.1:$P"
seq 1 40000 | sed 's/$/ a log record of ordinary length/' >"$W/in"; want=$(sha256sum <"$W/in")
fill() { # binary store: 40000 records in 20000 appends
  start "$1" "$2"; curl -s --noproxy '*' "${sig[@]}" -X PUT "http://127.0.0.1:$P/b"; "$1" append $E -batch-bytes 80 "$W/in" s3://b/log >/dev/null; stop; }
same() { start "$1" "$2"; [ "$(curl -s --noproxy '*' "${sig[@]}" "http://127.0.0.1:$P/b/log" | sha256sum)" = "$want" ] && echo same || echo DIFFERENT; stop; }
jb() { du -sB1 "$1/journal" | cut -f1; }
fold() { grep -c '"journalfold"' "$1/FORMAT.json"; }

A=$W/new; fill "$NEW" "$A"
echo "new store, not folded yet: feature $(fold "$A"); old build reads it: $(same "$OLD" "$A")"
"$NEW" gc -store "$A" -apply >/dev/null; "$NEW" journal seal -store "$A" -fold >/dev/null
echo "folded: feature $(fold "$A"), journal $(jb "$A") bytes; new build reads it: $(same "$NEW" "$A")"
"$OLD" verify -store "$A" 2>&1 | tail -1 | cut -c1-200; echo "old build on it: rc ${PIPESTATUS[0]}"
"$NEW" verify -store "$A" -deep >/dev/null; echo "new verify -deep: rc $?"
"$NEW" journal unseal -store "$A" >/dev/null; echo "unseal: rc $?, feature $(fold "$A")"
echo "old build reads the unsealed store: $(same "$OLD" "$A")"; "$OLD" verify -store "$A" -deep >/dev/null; echo "old verify -deep: rc $?"

B=$W/old; fill "$OLD" "$B"; "$OLD" gc -store "$B" -apply >/dev/null
"$NEW" gc -store "$B" -apply >/dev/null; echo "old store under the new build's gc: feature $(fold "$B"), journal $(jb "$B") bytes; old build reads it: $(same "$OLD" "$B")"
"$NEW" journal seal -store "$B" -fold | tr -d '\n ' | cut -c1-600; echo
echo "after journal seal -fold: feature $(fold "$B"), journal $(jb "$B") bytes; new build reads it: $(same "$NEW" "$B")"

C=$W/off; ZEROS3_JOURNAL_FOLD=off fill "$NEW" "$C"; "$NEW" gc -store "$C" -apply >/dev/null
echo "ZEROS3_JOURNAL_FOLD=off: feature $(fold "$C"), journal $(jb "$C") bytes; old build reads it: $(same "$OLD" "$C")"
