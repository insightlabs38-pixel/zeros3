#!/bin/bash
# cli.sh BINARY WORKDIR: inventory, release and collection with real processes against a local loopback server.
set -eu
Z=$1 W=$2; mkdir -p "$W"; cd "$W"
export AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=testsecret ZEROS3_REMOTE_ACCESS_KEY_ID=test ZEROS3_REMOTE_SECRET_ACCESS_KEY=testsecret
req() { curl -sf --noproxy '*' --aws-sigv4 aws:amz:us-east-1:s3 --user test:testsecret "$@"; }
"$Z" serve -store bucket -addr 127.0.0.1:19166 >srv.log 2>&1 & SRV=$!; trap 'kill $SRV' EXIT
"$Z" serve -store st -addr 127.0.0.1:19167 >st.log 2>&1 & ST=$!; sleep 1.5
req -X PUT http://127.0.0.1:19166/remote; req -X PUT http://127.0.0.1:19167/b
for i in 1 2 3 4; do head -c 1500000 /dev/urandom >f$i; req -T f$i http://127.0.0.1:19167/b/f$i; done
kill $ST; wait $ST || true
"$Z" tier move -store st -from hot -to cold -all -apply >/dev/null
"$Z" remote init -store st -endpoint http://127.0.0.1:19166 -bucket remote -cleaning '{"storage_gb_month":0.023}'
"$Z" remote manage -store st -init -confirm-no-unmanaged-copies -apply >/dev/null
"$Z" remote offload -store st -bundle-below 0 -apply -json >off.json
"$Z" remote backup create -store st -dest bk1 -json >bk.json
"$Z" serve -store st -addr 127.0.0.1:19167 >st.log 2>&1 & ST=$!; sleep 1.5
req -X DELETE http://127.0.0.1:19167/b/f1; req -X DELETE http://127.0.0.1:19167/b/f2
echo "== inventory beside the server"; "$Z" remote inventory -store st -json
kill $ST; wait $ST || true
"$Z" versions prune -store st -bucket b -keep-last 0 -apply >/dev/null; "$Z" gc -store st -apply >/dev/null
echo "== two objects deleted, the backup still names them"; "$Z" remote collect -store st -grace 0s -apply -json; "$Z" remote inventory -store st -json
"$Z" remote backup release -store st -id "$(sed -n 's/.*"backup_id": "\(.*\)".*/\1/p' bk.json | head -1)" -apply >/dev/null
echo "== released"; "$Z" remote collect -store st -grace 0s -apply -json; "$Z" remote inventory -store st -json
"$Z" verify -deep -store st | tail -2
