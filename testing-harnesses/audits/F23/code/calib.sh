#!/usr/bin/env bash
# calib.sh: calibrate the shaped link against a simple transfer baseline.
# Disposable backend (zeros3 serve) behind netproxy on its own ports; loadgen
# (keep-alive HTTP/1.1, no TLS: loopback only) PUTs and GETs fixed objects.
# Per regime: 20 sequential 1 KiB GETs (RTT + server), one 32 MiB GET (single
# stream), 4 concurrent 8 MiB GETs (shared aggregate), one 32 MiB PUT (up), and
# a 32 MiB PUT concurrent with 4x8 MiB GETs (duplex). Receipts: $W/cal/*.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
ZBIN=${ZBIN:-/home/user/bin/zeros3}; W=${W:-/home/user/f23w/cal}
BPORT=19400 PPORT=19401 CPORT=19402 LPORT=19403
source "$HERE/f23lib.sh"
stray_guard || exit 1
O=$W/cal; D=$W/data; mkdir -p "$O" "$D"
mk() { head -c $2 /dev/urandom >"$D/$1"; printf '{"key": "%s", "sha": "%s", "size": %d, "file": "%s"}\n' "$1" "$(sha256sum "$D/$1" | cut -c1-64)" $2 "$D/$1"; }
[ -f "$D/small.jsonl" ] || { mk k1 1024 >"$D/small.jsonl"; mk big 33554432 >"$D/big.jsonl"
  for i in 1 2 3 4; do mk m$i 8388608; done >"$D/four.jsonl"; mk up 33554432 >"$D/up.jsonl"; }
start_backend; start_proxy
L() { "$BIN/loadgen" "$@" -endpoint "http://127.0.0.1:$PPORT" -ak $RAK -sk $RSK -bucket f23remote; }
setnet unshaped 0 0 0; for f in small big four; do L put -manifest $D/$f.jsonl -lane seed -out $O/seed.jsonl >/dev/null; done
while read -r R RTT UP DN JIT; do
  setnet "$R-lat" $RTT $UP $DN $JIT; L read -manifest $D/small.jsonl -mode whole -count 20 -lane "$R-lat" -out $O/$R-lat.jsonl >/dev/null
  setnet "$R-one" $RTT $UP $DN $JIT; L read -manifest $D/big.jsonl -mode whole -lane "$R-one" -out $O/$R-one.jsonl >/dev/null
  setnet "$R-four" $RTT $UP $DN $JIT; L read -manifest $D/four.jsonl -mode whole -conc 4 -lane "$R-four" -out $O/$R-four.jsonl >/dev/null
  setnet "$R-up" $RTT $UP $DN $JIT; L put -manifest $D/up.jsonl -lane "$R-up" -out $O/$R-up.jsonl >/dev/null
  setnet "$R-duplex" $RTT $UP $DN $JIT
  L put -manifest $D/up.jsonl -lane "$R-duplex" -out $O/$R-duplex-up.jsonl >/dev/null & p=$!
  L read -manifest $D/four.jsonl -mode whole -conc 4 -lane "$R-duplex" -out $O/$R-duplex-down.jsonl >/dev/null; wait $p
done <<'PLAN'
unshaped 0 0 0 0
r20 20 1000 1000 0
r80 80 100 100 0
rj 40 200 200 10
PLAN
setnet idle 0 0 0; sleep 1.2
for r in unshaped r20 r80 rj; do for k in lat one four up duplex; do python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$r-$k" >"$O/$r-$k.trace"; done; done
python3 -I "$HERE/calsum.py" "$O" >"$O/CALIBRATION.tsv"
stop_all
