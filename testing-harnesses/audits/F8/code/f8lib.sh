#!/usr/bin/env bash
# F8 harness library: a real zeros3 binary as the local store, a second
# zeros3 serve as the disposable S3-compatible remote (DF22's approach), and
# curl SigV4 for every object PUT/GET. Loopback only; no real buckets.
# Usage: source f8lib.sh; requires ZBIN (engine binary) and W (scratch dir).
set -u
: "${ZBIN:?engine binary}" "${W:?scratch dir}"
AK=AKIAF8AUDITLOCAL0001; SK=F8AuditLocalSecretKeyForDisposableStore01
RAK=AKIAF8AUDITREMOTE001; RSK=F8AuditRemoteSecretKeyForDisposableEndp1
REG=us-east-1
BPORT=${BPORT:-19100}; LPORT=${LPORT:-19200}
export ZEROS3_REMOTE_ACCESS_KEY_ID=$RAK ZEROS3_REMOTE_SECRET_ACCESS_KEY=$RSK

s3() { # s3 METHOD URL AK SK [curl args...]
  local m=$1 u=$2 a=$3 s=$4; shift 4
  curl -sS --fail-with-body -X "$m" --aws-sigv4 "aws:amz:$REG:s3" --user "$a:$s" "$@" "$u"
}
waitport() { for _ in $(seq 100); do curl -s -o /dev/null "http://127.0.0.1:$1/" && return 0; sleep 0.1; done; echo "port $1 not up" >&2; return 1; }
start_backend() { mkdir -p "$W/backend"; "$ZBIN" serve -store "$W/backend" -addr 127.0.0.1:$BPORT -access-key $RAK -secret-key $RSK -region $REG >"$W/backend.log" 2>&1 & echo $! >"$W/backend.pid"; waitport $BPORT; s3 PUT "http://127.0.0.1:$BPORT/f8remote" $RAK $RSK -o /dev/null || true; }
stop_backend() { kill "$(cat "$W/backend.pid")" 2>/dev/null; wait "$(cat "$W/backend.pid")" 2>/dev/null; true; }
start_local() { "$ZBIN" serve -store "$W/store" -addr 127.0.0.1:$LPORT -access-key $AK -secret-key $SK -region $REG "$@" >>"$W/local.log" 2>&1 & echo $! >"$W/local.pid"; waitport $LPORT; }
stop_local() { kill "$(cat "$W/local.pid")" 2>/dev/null; wait "$(cat "$W/local.pid")" 2>/dev/null; true; }
put_obj() { s3 PUT "http://127.0.0.1:$LPORT/b/$1" $AK $SK -T "$2" -o /dev/null; }
del_obj() { s3 DELETE "http://127.0.0.1:$LPORT/b/$1" $AK $SK -o /dev/null; }
get_sha() { s3 GET "http://127.0.0.1:$LPORT/b/$1" $AK $SK -o - 2>/dev/null | sha256sum | cut -c1-64; }
# check_oracle FILE: every "key sha" line must read back exactly through a
# running local server; prints ok/bad counts and the bad keys.
check_oracle() { local ok=0 bad=0 bk=""; while read -r k h; do g=$(get_sha "$k"); if [ "$g" = "$h" ]; then ok=$((ok+1)); else bad=$((bad+1)); bk="$bk $k"; fi; done <"$1"; echo "oracle ok=$ok bad=$bad${bk:+ badkeys=$bk}"; }
PBIN=${PBIN:-$(dirname "$ZBIN")/faultproxy}; PPORT=${PPORT:-19101}
start_proxy() { "$PBIN" -listen 127.0.0.1:$PPORT -upstream http://127.0.0.1:$BPORT "$@" >>"$W/proxy.log" 2>&1 & echo $! >"$W/proxy.pid"; sleep 0.3; }
stop_proxy() { kill "$(cat "$W/proxy.pid")" 2>/dev/null; wait "$(cat "$W/proxy.pid")" 2>/dev/null; true; }
# remote_keys: the backend's object keys under the remote bucket.
remote_keys() { s3 GET "http://127.0.0.1:$BPORT/f8remote?list-type=2" $RAK $RSK | grep -o '<Key>[^<]*</Key>' | sed 's/<[^>]*>//g'; }
