#!/usr/bin/env bash
# F33 harness library: DF55's f23lib (disposable `zeros3 serve` remote behind netproxy, store
# under test as CLI or serve, loadgen), plus a peer endpoint for replication, step labels on
# the proxy trace and receipts. Loopback only; scratch credentials generated per $W.
set -u
: "${ZBIN:?engine binary}" "${W:?scratch dir}" "${BIN:?tools dir}"
ENG=${ENG:-/home/user/eng}
source "$ENG/testing-harnesses/deep-frontier/DF55/code/lanes/f23lib.sh"
F33C=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
NPORT=${NPORT:-19210}   # peer (replication target) serve port
RTT=${RTT:-20} MBIT=${MBIT:-200}
BKT=f23remote
start_peer() { mkdir -p "$W/peer"; "$ZBIN" serve -store "$W/peer" -addr 127.0.0.1:$NPORT -access-key $AK -secret-key $SK -region $REG >>"$W/peer.log" 2>&1 & echo $! >"$W/peer.pid"; waitport $NPORT; }
label() { setnet "$1" $RTT $MBIT $MBIT 0; }
# step NAME CMD...: one measured step; receipt in $O/NAME.json (+ .out/.err)
step() { local n=$1; shift; label "$n"; python3 -I "$F33C/meas.py" "$O/$n" -- "$@"; local rc=$?; setnet idle 0 0 0; return $rc; }
s3() { curl -sS --fail --aws-sigv4 "aws:amz:$REG:s3" --user "$AK:$SK" "$@"; }
QPORT=${QPORT:-19311} QCPORT=${QCPORT:-19312}  # shaper in front of the peer
start_peerproxy() { "$BIN/netproxy" -listen 127.0.0.1:$QPORT -control 127.0.0.1:$QCPORT -upstream http://127.0.0.1:$NPORT -log "$W/peerproxy.jsonl" >>"$W/peerproxy.log" 2>&1 & echo $! >"$W/peerproxy.pid"; waitport $QCPORT; }
peernet() { curl -sS -X POST "http://127.0.0.1:$QCPORT/set" -d "{\"label\":\"$1\",\"rtt_ms\":$2,\"up_mbit\":$3,\"down_mbit\":$3,\"jitter_ms\":0,\"rules\":[]}" >/dev/null; }
# load GENDIR: directory sync of a generation into s3://b/ through the local server (running)
load() { "$ZBIN" sync -endpoint http://127.0.0.1:$LPORT -access-key $AK -secret-key $SK -region $REG "$1/" s3://b/ >"$W/sync.log" 2>&1; }
snap() { "$ZBIN" snapshot create -endpoint http://127.0.0.1:$LPORT -access-key $AK -secret-key $SK -region $REG -json s3://b/ | python3 -Ic 'import json,sys; print(json.load(sys.stdin)["snapshot_id"])'; }
# stop everything this harness starts, then refuse to go on while any harness port still
# answers: waitport would otherwise accept a stale server from an earlier run (it happened
# once in dev screening: a leftover backend served a deleted directory).
stop_f33() { stopp peerproxy; stopp peer; stop_all; }
ports_free() { local p; for p in $BPORT $PPORT $CPORT $LPORT $NPORT $QPORT $QCPORT; do
  if curl -s -o /dev/null --max-time 1 "http://127.0.0.1:$p/"; then echo "port $p busy (stale server?)" >&2; return 1; fi; done; }
