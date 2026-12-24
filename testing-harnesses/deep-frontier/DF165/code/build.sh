#!/usr/bin/env bash
# SET=dev|held PACK=KiB OFF=port-offset build.sh: put the corpus, recode it cold, offload it through the proxy.
. $(dirname $0)/lib.sh; rm -rf $D; mkdir -p $D
L_STORE=$D/store L_PACK_KIB=${PACK:-65536} $BIN/lab-base -test.run '^TestDF165Build$' -test.timeout 30m | tail -3
start; curl -sS -X PUT --aws-sigv4 aws:amz:us-east-1:s3 --user "$ZEROS3_REMOTE_ACCESS_KEY_ID:$ZEROS3_REMOTE_SECRET_ACCESS_KEY" http://127.0.0.1:$BPORT/lab165
$BIN/z-base remote init -store $D/store -endpoint http://127.0.0.1:$PPORT -bucket lab165 -region us-east-1 >/dev/null
$BIN/z-base remote offload -store $D/store -apply -json >$D/offload.json; $BIN/z-base remote status -store $D/store -json | head -14
