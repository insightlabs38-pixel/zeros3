#!/usr/bin/env bash
# DF56 old-reader/new-reader lane. Usage: compat.sh BIN_DIR OUT SCRATCH
set -uo pipefail
B=$1 OUT=$2 S=$3; mkdir -p "$OUT" "$S"; st=$S/compat; rm -rf "$st"
log() { echo "$*" | tee -a "$OUT/compat.txt"; }
: > "$OUT/compat.txt"
"$B/iobench" put -bin "$B/zeros3-df55" -store "$st" -label c-df55 -n 200 -size 3000 -manifest "$S/m1.json" -out "$S/c.jsonl" | tail -1 | tee -a "$OUT/compat.txt"
grep -q txnpub "$st/FORMAT.json" && log "UNEXPECTED: DF55 wrote txnpub" || log "ok: DF55 store has no txnpub"
"$B/iobench" put -bin "$B/zeros3-df56" -env ZEROS3_PUBLICATION=txn -keep -keyprefix t -store "$st" -label c-txn -n 200 -size 3000 -manifest "$S/m2.json" -out "$S/c.jsonl" | tail -1 | tee -a "$OUT/compat.txt"
grep -q txnpub "$st/FORMAT.json" && log "ok: txnpub fence present after the DF56 txn owner" || log "FAIL: no fence"
out=$("$B/zeros3-df55" verify -store "$st" 2>&1); rc=$?
log "DF55 verify on the fenced store: exit $rc: $(echo "$out" | tail -1)"
[ $rc -ne 0 ] && echo "$out" | grep -q '"txnpub" feature' && log "ok: older binary refuses" || log "FAIL: older binary did not refuse"
out=$("$B/zeros3-df55" serve -store "$st" -addr 127.0.0.1:0 2>&1 & p=$!; sleep 2; kill $p 2>/dev/null; wait $p 2>/dev/null); log "DF55 serve: $(echo "$out" | grep -m1 -o 'requires the "txnpub" feature[^"]*' || echo "$out" | tail -1)"
out=$("$B/zeros3-df56" verify -deep -store "$st" 2>&1); rc=$?
log "DF56 (split writer) verify -deep: exit $rc: $(echo "$out" | tail -1)"
for m in m1 m2; do "$B/iobench" get -bin "$B/zeros3-df56" -store "$st" -manifest "$S/$m.json" -label c-get-$m -out "$S/c.jsonl" 2>&1 | tail -1 | tee -a "$OUT/compat.txt"; done
