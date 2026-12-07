#!/usr/bin/env bash
# F23 harness library. Real binaries over loopback: a disposable zeros3 serve
# as the S3-compatible remote (BPORT), netproxy (PPORT data, CPORT control)
# shaping and recording every remote request, the store under test as zeros3
# serve (LPORT) or as zeros3 CLI commands, and loadgen as the signed client.
# No real buckets, no cloud credentials, scratch directories only.
# Requires: ZBIN (engine), W (scratch dir); optional BIN (tools dir).
set -u
: "${ZBIN:?engine binary}" "${W:?scratch dir}"
BIN=${BIN:-/home/user/bin}
# Credentials for the two loopback endpoints are generated per scratch dir
# ($W/.f23keys, never published) and authenticate nothing else.
mkdir -p "$W"
[ -f "$W/.f23keys" ] || { r() { od -An -tx1 -N"$1" /dev/urandom | tr -d ' \n'; }
  printf 'AK=AKF23L%s\nSK=%s\nRAK=AKF23R%s\nRSK=%s\n' "$(r 6)" "$(r 20)" "$(r 6)" "$(r 20)" >"$W/.f23keys"; chmod 600 "$W/.f23keys"; }
. "$W/.f23keys"
REG=us-east-1
BPORT=${BPORT:-19300}; PPORT=${PPORT:-19301}; CPORT=${CPORT:-19302}; LPORT=${LPORT:-19200}
export ZEROS3_REMOTE_ACCESS_KEY_ID=$RAK ZEROS3_REMOTE_SECRET_ACCESS_KEY=$RSK
mkdir -p "$W"
waitport() { for _ in $(seq 200); do curl -s -o /dev/null "http://127.0.0.1:$1/" && return 0; sleep 0.05; done; echo "port $1 not up" >&2; return 1; }
stray_guard() { # refuse to start when a stray engine/proxy holds our ports
  for p in $BPORT $PPORT $CPORT $LPORT; do if curl -s -o /dev/null "http://127.0.0.1:$p/"; then echo "port $p busy (stray process)" >&2; return 1; fi; done; }
start_backend() { mkdir -p "$W/backend"; "$ZBIN" serve -store "$W/backend" -addr 127.0.0.1:$BPORT -access-key $RAK -secret-key $RSK -region $REG ${BARGS:-} >"$W/backend.log" 2>&1 & echo $! >"$W/backend.pid"; waitport $BPORT
  curl -sS -X PUT --aws-sigv4 "aws:amz:$REG:s3" --user "$RAK:$RSK" "http://127.0.0.1:$BPORT/f23remote" -o /dev/null; }
start_proxy() { "$BIN/netproxy" -listen 127.0.0.1:$PPORT -control 127.0.0.1:$CPORT -upstream http://127.0.0.1:$BPORT -log "$W/proxy.jsonl" >>"$W/proxy.log" 2>&1 & echo $! >"$W/proxy.pid"; waitport $CPORT; }
# setnet LABEL RTT_MS UP_MBIT DOWN_MBIT [JITTER_MS] [RULES_JSON]
setnet() { curl -sS -X POST "http://127.0.0.1:$CPORT/set" -d "{\"label\":\"$1\",\"rtt_ms\":$2,\"up_mbit\":$3,\"down_mbit\":$4,\"jitter_ms\":${5:-0},\"rules\":${6:-[]}}" >/dev/null; }
pstats() { curl -sS "http://127.0.0.1:$CPORT/stats"; }
start_local() { "$ZBIN" serve -store "$W/store" -addr 127.0.0.1:$LPORT -access-key $AK -secret-key $SK -region $REG "$@" >>"$W/local.log" 2>&1 & echo $! >"$W/local.pid"; waitport $LPORT; }
stopp() { local f="$W/$1.pid"; [ -f "$f" ] || return 0; kill "$(cat "$f")" 2>/dev/null; for _ in $(seq 100); do kill -0 "$(cat "$f")" 2>/dev/null || break; sleep 0.05; done; rm -f "$f"; }
stop_all() { stopp local; stopp proxy; stopp backend; }
lg() { "$BIN/loadgen" "$@" -endpoint "http://127.0.0.1:$LPORT" -ak $AK -sk $SK; }
# remote_bytes: bytes the backend store holds (allocation), for economics.
alloc() { du -sB1 "$1" 2>/dev/null | cut -f1; }
