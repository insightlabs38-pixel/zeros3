# DF165 lab: real `zeros3 serve` as the remote endpoint behind DF80's netproxy (loopback only), the store under test
# read in process by the lab binary. W: work dir. Each SET has its own ports. Sourced by build.sh and run.sh.
set -u
W=${W:-/tmp/w165}; BIN=$W/bin; SET=${SET:?}; D=$W/$SET-${PACK:-65536}
OFF=${OFF:-0}; BPORT=$((19300+OFF)); PPORT=$((19301+OFF)); CPORT=$((19302+OFF))
export ZEROS3_REMOTE_ACCESS_KEY_ID=AKDF165LAB0000000001 ZEROS3_REMOTE_SECRET_ACCESS_KEY=df165-lab-loopback-only-secret-000000001
export ZEROS3_CHUNK_CACHE_MIB=${CHUNK_MIB:-4} ZEROS3_WINDOW_CACHE_MIB=4 L_SRC=$W/$SET
up() { for _ in $(seq 200); do curl -s -o /dev/null "http://127.0.0.1:$1/" && return 0; sleep 0.05; done; return 1; }
start() { mkdir -p $D/backend
  $BIN/z-base serve -store $D/backend -addr 127.0.0.1:$BPORT -access-key $ZEROS3_REMOTE_ACCESS_KEY_ID -secret-key $ZEROS3_REMOTE_SECRET_ACCESS_KEY -region us-east-1 -maintenance-interval 0 >$D/backend.log 2>&1 & B=$!
  up $BPORT; $BIN/netproxy -listen 127.0.0.1:$PPORT -control 127.0.0.1:$CPORT -upstream http://127.0.0.1:$BPORT -log /dev/null >$D/proxy.log 2>&1 & P=$!
  up $CPORT; trap 'kill $B $P 2>/dev/null; wait 2>/dev/null' EXIT; }
net() { curl -sS -X POST http://127.0.0.1:$CPORT/set -d "{\"label\":\"x\",\"rtt_ms\":$1,\"up_mbit\":$2,\"down_mbit\":$2,\"jitter_ms\":0,\"rules\":[]}" >/dev/null; }
