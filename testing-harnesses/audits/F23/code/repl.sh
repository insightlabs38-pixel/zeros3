#!/usr/bin/env bash
# repl.sh REGIME RTT UP DOWN: `zeros3 replicate -recursive` from the store
# under test (zeros3 serve at LPORT, the set in local cold packs) to a fresh
# scratch ZeroS3 destination (zeros3 serve at BPORT) reached through the
# shaping proxy. After each lane an independent oracle (loadgen, own SigV4)
# reads every destination object whole and compares bytes and SHA-256 with
# the manifest, and a signed LIST checks there are no extra keys.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f23lib.sh"
R=$1; RTT=$2; UP=$3; DN=$4; SET=${SET:-/home/user/f23w/sets/dev}; LANES=${LANES:-init-p3 init-p1}
O=$W/repl; mkdir -p $O
srcfresh() { stopp local; rm -rf "$W/store"; cp -a "$W/store.cold" "$W/store"; start_local ${LARGS:-}; }
dstfresh() { stopp backend; rm -rf "$W/backend"; start_backend
  curl -sS -X PUT --aws-sigv4 "aws:amz:$REG:s3" --user "$RAK:$RSK" "http://127.0.0.1:$BPORT/rdst" -o /dev/null; }
oracle() { local l=$1 man=$2
  "$BIN/loadgen" read -manifest "$man" -bucket rdst -endpoint "http://127.0.0.1:$BPORT" -ak $RAK -sk $RSK -lane "$R-$l-oracle" -mode whole -conc 4 -out "$O/$R-$l.oracle.jsonl" >"$O/$R-$l.oracle.txt"; echo "oracle_rc=$?" >>"$O/$R-$l.oracle.txt"
  curl -sS --aws-sigv4 "aws:amz:$REG:s3" --user "$RAK:$RSK" "http://127.0.0.1:$BPORT/rdst?list-type=2&max-keys=1000" | grep -o '<Key>[^<]*</Key>' | sort >"$O/$R-$l.keys"
  python3 -I -c "import json,sys; m=sorted('<Key>'+json.loads(l)['key']+'</Key>' for l in open(sys.argv[1])); k=open(sys.argv[2]).read().split(); print('keys_match' if m==k else 'KEYS_DIFFER', len(m), len(k))" "$man" "$O/$R-$l.keys" >>"$O/$R-$l.oracle.txt"; cat "$O/$R-$l.oracle.txt" | tr '\n' ' '; echo; }
rep() { local l=$1 L="$R-$1${RUN:+-$RUN}"; shift; setnet "$L" $RTT $UP $DN ${JIT:-0} "${RULES:-[]}"
  python3 -I "$HERE/meas.py" "$O/$R-$l.meas" -- "$ZBIN" replicate -recursive -from "http://127.0.0.1:$LPORT" -to "http://127.0.0.1:$PPORT" \
     -from-access-key $AK -from-secret-key $SK -to-access-key $RAK -to-secret-key $RSK -region $REG "$@" s3://b/ s3://rdst/ 2>"$O/$R-$l.err"
  setnet "$L-after" 0 0 0; sleep 1.2; python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$L" >"$O/$R-$l.trace"
  echo "== $R $l $(cat $O/$R-$l.meas)"; tail -c 300 "$O/$R-$l.err"; cut -c1-300 "$O/$R-$l.trace"; }
for l in $LANES; do case $l in
  init-p3) srcfresh; dstfresh; rep init-p3; oracle init-p3 $SET/manifest.jsonl ;;
  init-p1) srcfresh; dstfresh; rep init-p1 -protocol3=false; oracle init-p1 $SET/manifest.jsonl ;;
  init-wire) srcfresh; dstfresh; rep init-wire -wire-link-mbit $DN; oracle init-wire $SET/manifest.jsonl ;;
  rerun) rep rerun -incremental ${RFLAGS:-}; oracle rerun $SET/manifest.jsonl ;;     # nothing changed since the last lane
  incr) lg put -manifest $SET2/delta.jsonl -bucket b -conc 2 -lane $R-mutate -out $O/$R-mutate.jsonl >/dev/null
     rep incr -incremental ${RFLAGS:-}; oracle incr $SET2/manifest.jsonl ;;
  interrupt) srcfresh; dstfresh; RULES=${IRULES:?} rep interrupt
     # whatever the interrupted run left visible must be exact (no partial object becomes visible)
     curl -sS --aws-sigv4 "aws:amz:$REG:s3" --user "$RAK:$RSK" "http://127.0.0.1:$BPORT/rdst?list-type=2&max-keys=1000" | grep -o '<Key>[^<]*</Key>' | sed 's/<[^>]*>//g' >"$O/$R-interrupt.visible"
     python3 -I -c "import json,sys; v=set(open(sys.argv[2]).read().split()); [print(l,end='') for l in open(sys.argv[1]) if json.loads(l)['key'] in v]" $SET/manifest.jsonl "$O/$R-interrupt.visible" >"$O/$R-interrupt.vis.jsonl"
     echo "visible after interrupt: $(grep -c . "$O/$R-interrupt.visible")"
     if [ -s "$O/$R-interrupt.vis.jsonl" ]; then "$BIN/loadgen" read -manifest "$O/$R-interrupt.vis.jsonl" -bucket rdst -endpoint "http://127.0.0.1:$BPORT" -ak $RAK -sk $RSK -lane "$R-interrupt-visible" -mode whole -out "$O/$R-interrupt.visible.jsonl"; echo "visible_oracle_rc=$?"; fi
     RULES='[]' rep resume ${RFLAGS:-}; oracle resume $SET/manifest.jsonl ;;
esac; done
stopp local
