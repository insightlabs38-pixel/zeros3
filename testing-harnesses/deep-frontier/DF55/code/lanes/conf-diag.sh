#!/usr/bin/env bash
# conf.sh PLAN: F23 confirmation per HOLDOUT.md on the holdout store in $W.
# PLAN lines: "REGIME RTT UP DOWN JITTER REP VARIANTS LANES [RULES_JSON]".
# Every lane starts from the snapshot pair; after a lane that changes the
# store, an independent check reads every object with loadgen (own SigV4,
# SHA-256 against the manifest) through the INCUMBENT serve, unshaped, and
# runs the incumbent's verify -deep. Receipts: $W/conf/<tag>.{meas,trace,check}
set -u
HERE=/home/user/zeros3/testing-harnesses/deep-frontier/DF55/code/lanes
INC=${INC:?incumbent binary}; CAND=${CAND:?candidate binary}
ZBIN=$INC; source "$HERE/f23lib.sh"
SET=${SET:?holdout set dir}; O=$W/conf; mkdir -p $O
bin() { case $1 in INC) echo $INC;; INC2) echo ${INC2:?};; CAND) echo $CAND;; esac; }
fresh() { stopp local; stopp backend; rm -rf "$W/store" "$W/backend"; cp -a "$W/store.$1" "$W/store"; cp -a "$W/backend.$1" "$W/backend"; start_backend; }
idle() { setnet "idle" 0 0 0; }
run() { local tag=$1; shift; setnet "$tag" $RTT $UP $DN $JIT "$RULES"
  python3 -I "$HERE/meas.py" "$O/$tag.meas" -- "$@" 2>"$O/$tag.err"; idle; sleep 1.2
  python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$tag" >"$O/$tag.trace"; }
check() { local tag=$1 dir=$2; idle  # incumbent reads everything back, unshaped
  ZBIN=$INC; W2=$W; "$INC" serve -store "$dir" -addr 127.0.0.1:$LPORT -access-key $AK -secret-key $SK -region $REG >>"$W/check.log" 2>&1 & local sp=$!; waitport $LPORT
  "$BIN/loadgen" read -manifest "$SET/manifest.jsonl" -bucket b -endpoint "http://127.0.0.1:$LPORT" -ak $AK -sk $SK -lane "$tag-check" -mode whole -conc 4 -out "$O/$tag.check.jsonl" >"$O/$tag.check"; echo "read_rc=$?" >>"$O/$tag.check"
  kill $sp; wait $sp 2>/dev/null
  "$INC" verify -store "$dir" -deep -json >"$O/$tag.verify.json" 2>>"$O/$tag.check"; echo "verify_rc=$?" >>"$O/$tag.check"
  python3 -I -c "import json,sys; d=json.load(open(sys.argv[1])); print('verify_corrupt=%d verify_missing=%d verify_invalid=%d' % (d['corrupt'], d['missing'], d['invalid']))" "$O/$tag.verify.json" >>"$O/$tag.check" 2>&1
  rm -f "$O/$tag.check.jsonl"; }
lane() { local V=$1 l=$2 tag="$REGIME-r$REP-$1-$2"; local Z; Z=$(bin $V)
  case $l in
    offload) fresh cold; run $tag $Z remote offload -store $W/store -apply -json -bundle-below 1048576; check $tag $W/store ;;
    recall) fresh offloaded; run $tag $Z remote recall -store $W/store -apply -json; check $tag $W/store ;;
    tiermove) fresh offloaded; run $tag $Z tier move -store $W/store -from cold -to warm -all -apply -json; check $tag $W/store ;;
    scrub) fresh offloaded; run $tag $Z scrub -store $W/store ;;
    verifydeep) fresh offloaded; run $tag $Z verify -store $W/store -deep -json
       python3 -I -c "import json,sys; d=json.load(open(sys.argv[1])); print('verify_corrupt=%d verify_missing=%d verify_invalid=%d' % (d['corrupt'], d['missing'], d['invalid']))" "$O/$tag.meas.out" >"$O/$tag.check" 2>&1 ;;
    backup) fresh offloaded; idle; $Z remote manage -store $W/store -takeover -previous-owner-stopped -apply >/dev/null 2>&1 || echo takeover-failed >"$O/$tag.err"
       rm -rf "$W/bk-$V"; run $tag $Z remote backup create -store $W/store -dest "$W/bk-$V" ;;
    restore) rm -rf "$W/rs-$V"; run $tag $Z remote backup restore -artifact "$W/bk-$V" -dest "$W/rs-$V" -mode local; check $tag "$W/rs-$V" ;;
    fgsparse|fgwhole) fresh offloaded; ZBIN=$Z start_local; local m=sparse; [ $l = fgwhole ] && m=whole
       setnet "$tag" $RTT $UP $DN $JIT "$RULES"
       if [ $m = sparse ]; then lg read -manifest $SET/manifest.jsonl -bucket b -lane $tag -mode sparse -len 4096 -count 100 -conc 1 -seed 31 -out $O/$tag.ops.jsonl >"$O/$tag.check"
       else lg read -manifest $SET/manifest.jsonl -bucket b -lane $tag -mode whole -conc 1 -out $O/$tag.ops.jsonl >"$O/$tag.check"; fi
       echo "read_rc=$?" >>"$O/$tag.check"; idle; grep VmHWM /proc/$(cat $W/local.pid)/status >>"$O/$tag.check"; stopp local; sleep 1.2
       python3 -I "$HERE/ptrace.py" "$W/proxy.jsonl" "$tag" >"$O/$tag.trace"; python3 -I "$HERE/lgsum.py" $O/$tag.ops.jsonl >"$O/$tag.sum"; gzip -f $O/$tag.ops.jsonl ;;
  esac
  echo "$(date -u +%T) $tag $(cut -c1-90 $O/$tag.meas 2>/dev/null) $(tr '\n' ' ' <$O/$tag.check 2>/dev/null | cut -c1-160)"; }
while read -r REGIME RTT UP DN JIT REP VARIANTS LANES RULES; do
  [ -z "${REGIME:-}" ] || [ "${REGIME:0:1}" = "#" ] && continue
  RULES=${RULES:-[]}
  for V in ${VARIANTS//,/ }; do for l in ${LANES//,/ }; do
    case "$V:$l" in INC2:recall|INC2:restore) continue;; esac
    lane $V $l
  done; done
done <"$1"
stopp local
