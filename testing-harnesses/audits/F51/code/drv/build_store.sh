#!/bin/bash
# F51: build a multi-tenant store through the S3 path. usage: build_store.sh BIN STORE PORT ORACLE SNAP_AT tenant=dir...
# Versions of all tenants are interleaved (v0 of each, then v1 of each, ...), each version a PUT of every file
# (same keys: earlier contents become retained history). After version SNAP_AT the first tenant takes a snapshot.
# SEQ=1: tenants one after the other instead (all versions of the first, then the second, ...): an owner-ordered
# arrival, the layout an owner-affine writer would produce.
set -euo pipefail
# Lab credentials only: never pass the environment's AWS credentials to the lab server or client.
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_REGION
BIN=$1 STORE=$2 PORT=$3 ORACLE=$4 SNAP_AT=$5; shift 5
LAB=${LAB:-/home/user/bin/f51lab}
rm -rf "$STORE"; : > "$ORACLE"
"$BIN" serve -store "$STORE" -addr 127.0.0.1:$PORT > "$STORE.serve.log" 2>&1 &
SP=$!; trap "kill $SP 2>/dev/null; wait $SP 2>/dev/null" EXIT
for i in $(seq 1 100); do curl -s -o /dev/null http://127.0.0.1:$PORT/ && break; sleep 0.1; done
maxv=0
for t in "$@"; do d=${t#*=}; n=$(ls -d $d/[0-9][0-9] | wc -l); [ $n -gt $maxv ] && maxv=$n; done
first=${1%%=*}
if [ "${SEQ:-0}" = 1 ]; then
  for t in "$@"; do b=${t%%=*}; d=${t#*=}
    for v in $(seq 0 $((maxv-1))); do vv=$(printf %02d $v); [ -d $d/$vv ] || continue
      "$LAB" put -endpoint http://127.0.0.1:$PORT -bucket $b -dir $d/$vv -conc 8 -oracle "$ORACLE" >/dev/null
      if [ "$b" = "$first" ] && [ "$v" = "$SNAP_AT" ]; then "$BIN" snapshot create -endpoint http://127.0.0.1:$PORT s3://$first > "$STORE.snap.txt"; fi
    done
  done
else
for v in $(seq 0 $((maxv-1))); do
  vv=$(printf %02d $v)
  for t in "$@"; do b=${t%%=*}; d=${t#*=}
    [ -d $d/$vv ] || continue
    "$LAB" put -endpoint http://127.0.0.1:$PORT -bucket $b -dir $d/$vv -conc 8 -oracle "$ORACLE" >/dev/null
  done
  if [ "$v" = "$SNAP_AT" ]; then "$BIN" snapshot create -endpoint http://127.0.0.1:$PORT s3://$first > "$STORE.snap.txt"; fi
done
fi
"$LAB" verify -endpoint http://127.0.0.1:$PORT -oracle "$ORACLE"
kill $SP; wait $SP 2>/dev/null || true; trap - EXIT
