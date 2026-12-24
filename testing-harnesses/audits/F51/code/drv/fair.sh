#!/bin/bash
# F51 fairness run: fresh store, one server, the lab's mixed tenants (SYNTHETIC bodies). usage: fair.sh BIN SPEC OUT LABEL [serve flags...]
set -euo pipefail
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_REGION
BIN=$1 SPEC=$2 OUT=$3 LABEL=$4; shift 4
ST=${STORE_DIR:-/home/user/data/fair-store}; PORT=${PORT:-9153}
rm -rf $ST; "$BIN" serve -store $ST -addr 127.0.0.1:$PORT "$@" > $ST.log 2>&1 & SP=$!
for i in $(seq 1 100); do curl -s -o /dev/null http://127.0.0.1:$PORT/ && break; sleep 0.1; done
/home/user/bin/f51lab mixed -endpoint http://127.0.0.1:$PORT -spec $SPEC -out $OUT -label $LABEL > /dev/null
kill $SP; wait $SP 2>/dev/null || true; rm -rf $ST
