#!/usr/bin/env bash
# E3: offload/recall/collect under upload loss, read-back corruption, 503
# storms and real SIGKILLs (no test hooks) at unscripted points.
# Oracle after every case: all acknowledged objects read back exactly.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f8lib.sh"
CASE=$1; export RPORT=$PPORT
offload() { "$ZBIN" remote offload -store "$W/store" -apply -json "$@" 2>&1; }
summ() { tee "$W/last.out" | tr -d ' \n' | grep -oE '"(packs|objects|deleted|pending_sidecars_cleared|aborted_uploads|retired_sidecars_removed|live_objects|kept_in_grace|retries|failures)":(\[[^]]*\]|[0-9]+)' | tr '\n' ' '; grep -h "^zeros3:" "$W/last.out" | cut -c1-220; echo; }
state() { echo "state: stubs=$(ls "$W/store/tiers/cold/packs" | grep -c '\.remote$') retired=$(ls "$W/store/tiers/cold/packs" | grep -c 'remote-retired') stage=$(find "$W/store" -path '*tmp*' -type f | wc -l) remote=$(remote_keys | wc -l)"; }
oracle() { start_local; check_oracle "$W/bodies/oracle.txt"; stop_local; }
case $CASE in
lostput)  start_proxy -drop-put packs/; NO_OFFLOAD=1 "$HERE/setup_offloaded.sh" 4 1200000 >/dev/null 2>&1
          echo "offload with uploads acknowledged but never stored:"; offload | tail -1; state; oracle ;;
badread)  start_proxy -corrupt-get packs/; NO_OFFLOAD=1 "$HERE/setup_offloaded.sh" 4 1200000 >/dev/null 2>&1
          echo "offload with read-back corrupted in flight:"; offload | tail -1; state; oracle
          stop_proxy; start_proxy; echo "collect (orphans from the refused offload):"; sleep 2; "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json | summ; state ;;
storm)    start_proxy -p503 0.35; NO_OFFLOAD=1 "$HERE/setup_offloaded.sh" 8 1200000 >/dev/null 2>&1
          for i in 1 2 3; do echo "offload attempt $i (35% 503):"; offload | summ; done; state; oracle ;;
killoffload) start_proxy; NO_OFFLOAD=1 "$HERE/setup_offloaded.sh" 3 40000000 >/dev/null 2>&1
          stop_proxy; start_proxy -rate 8000000
          ( "$ZBIN" remote offload -store "$W/store" -apply -json >"$W/ko.json" 2>&1 & echo $! >"$W/ko.pid"; wait ) & sleep 3.5; kill -9 "$(cat "$W/ko.pid")"; sleep 0.5
          echo "SIGKILL during multipart upload at 3.5 s:"; state
          echo "uploads in progress: $(s3 GET "http://127.0.0.1:$BPORT/f8remote?uploads" $RAK $RSK | grep -c '<UploadId>')"
          oracle; stop_proxy; start_proxy; sleep 2
          echo "collect:"; "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json | summ
          echo "uploads in progress after collect: $(s3 GET "http://127.0.0.1:$BPORT/f8remote?uploads" $RAK $RSK | grep -c '<UploadId>')"
          echo "rerun offload:"; offload | summ; state; oracle ;;
killrecall) start_proxy; "$HERE/setup_offloaded.sh" 3 40000000 >/dev/null 2>&1; state
          stop_proxy; start_proxy -rate 8000000
          ( "$ZBIN" remote recall -store "$W/store" -apply -json >"$W/kr.json" 2>&1 & echo $! >"$W/kr.pid"; wait ) & sleep 3; kill -9 "$(cat "$W/kr.pid")"; sleep 0.5
          echo "SIGKILL during recall download at 3 s:"; state; oracle
          stop_proxy; start_proxy; echo "rerun recall:"; "$ZBIN" remote recall -store "$W/store" -apply -json | summ; state; oracle
          sleep 2; echo "collect:"; "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json | summ; state; oracle ;;
killcollect) start_proxy; "$HERE/setup_offloaded.sh" 12 1200000 >/dev/null 2>&1
          "$ZBIN" remote recall -store "$W/store" -apply -json >/dev/null; state; stop_proxy; start_proxy -rate 2000; sleep 2
          ( "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json >"$W/kc.json" 2>&1 & echo $! >"$W/kc.pid"; wait ) & sleep 2; kill -9 "$(cat "$W/kc.pid")"; sleep 0.5
          echo "SIGKILL during collect:"; state; stop_proxy; start_proxy
          echo "collect again:"; "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json | summ; state
          echo "collect a third time:"; "$ZBIN" remote collect -store "$W/store" -grace 1s -apply -json | summ; state; oracle ;;
esac
