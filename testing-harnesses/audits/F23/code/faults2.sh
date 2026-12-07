#!/usr/bin/env bash
# faults2.sh: remote-state faults for recall on the holdout snapshot, INC and CAND.
#  nocreds:  remote credentials absent from the environment
#  missing:  one remote pack object deleted from the endpoint
#  corrupt:  one byte flipped inside one remote pack object (same key, re-PUT)
# Expect: the command fails closed (non-zero, no stub replaced by a wrong local pack), the incumbent
# verify -deep reports the fault (or is clean for nocreds), and after the remote is repaired a rerun
# recalls everything exact. Receipts: $W/faults2/*.
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
INC=/home/user/bin/zeros3; CAND=/home/user/bin/zeros3-f23p3a1
ZBIN=$INC; source "$HERE/f23lib.sh"
SET=${SET:?}; O=$W/faults2; mkdir -p $O
fresh() { stopp local; stopp backend; rm -rf "$W/store" "$W/backend"; cp -a "$W/store.offloaded" "$W/store"; cp -a "$W/backend.offloaded" "$W/backend"; start_backend; }
s3() { curl -sS --aws-sigv4 "aws:amz:$REG:s3" --user "$RAK:$RSK" "$@"; }
# victim: the largest offloaded pack; its full object key (prefix/repository id/packs/...) from the trace
big=$(ls -S "$W/store.offloaded"/tiers/cold/packs/*.pack | head -1); id=$(basename "$big" .pack)
key=$(grep -o "\"path\":\"/f23remote/[^\"]*$id.pack\"" "$W/proxy.jsonl" | head -1 | sed 's|"path":"/f23remote/||; s|"$||')
[ -n "$key" ] || { echo "victim key not found" >&2; exit 1; }
echo "victim object: $(basename "$key")" >$O/victim.txt
stubs() { find "$W/store" -name '*.remote' | wc -l; }
for V in INC CAND; do Z=$INC; [ $V = CAND ] && Z=$CAND
  for f in nocreds missing corrupt; do tag=$f-$V; fresh; setnet "$tag" 0 0 0
    case $f in
      missing) s3 -X DELETE "http://127.0.0.1:$BPORT/f23remote/$key" -o /dev/null ;;
      corrupt) s3 "http://127.0.0.1:$BPORT/f23remote/$key" -o $O/obj.bin
               python3 -I -c "import sys; p=sys.argv[1]; b=bytearray(open(p,'rb').read()); i=len(b)//2; b[i]^=0x55; open(p,'wb').write(b)" $O/obj.bin
               s3 -X PUT --data-binary @$O/obj.bin "http://127.0.0.1:$BPORT/f23remote/$key" -o /dev/null; rm -f $O/obj.bin ;;
    esac
    before=$(stubs)
    if [ $f = nocreds ]; then env -u ZEROS3_REMOTE_ACCESS_KEY_ID -u ZEROS3_REMOTE_SECRET_ACCESS_KEY "$Z" remote recall -store $W/store -apply -json >$O/$tag.out 2>$O/$tag.err; rc=$?
    else "$Z" remote recall -store $W/store -apply -json >$O/$tag.out 2>$O/$tag.err; rc=$?; fi
    after=$(stubs)
    "$INC" verify -store $W/store -deep -json >$O/$tag.verify.json 2>>$O/$tag.err; vrc=$?
    vs=$(python3 -I -c "import json,sys; d=json.load(open(sys.argv[1])); print('corrupt=%d missing=%d invalid=%d' % (d['corrupt'], d['missing'], d['invalid']))" $O/$tag.verify.json 2>/dev/null)
    # repair the remote (restore the snapshot's endpoint) and rerun with the same binary
    stopp backend; rm -rf "$W/backend"; cp -a "$W/backend.offloaded" "$W/backend"; start_backend
    "$Z" remote recall -store $W/store -apply -json >$O/$tag.rerun.out 2>>$O/$tag.err; rrc=$?
    ZBIN=$INC; "$INC" serve -store "$W/store" -addr 127.0.0.1:$LPORT -access-key $AK -secret-key $SK -region $REG >>"$W/check.log" 2>&1 & sp=$!; waitport $LPORT
    "$BIN/loadgen" read -manifest "$SET/manifest.jsonl" -bucket b -endpoint "http://127.0.0.1:$LPORT" -ak $AK -sk $SK -lane "$tag-check" -mode whole -conc 4 -out $O/$tag.check.jsonl >$O/$tag.check; crc=$?
    kill $sp; wait $sp 2>/dev/null; rm -f $O/$tag.check.jsonl
    echo "$tag recall_rc=$rc stubs_before=$before stubs_after=$after verify_rc=$vrc $vs rerun_rc=$rrc readback_rc=$crc $(tr '\n' ' ' <$O/$tag.check | cut -c1-80) err=$(head -c 160 $O/$tag.err | tr '\n' ' ')" | tee -a $O/summary.txt
  done
done
setnet idle 0 0 0
