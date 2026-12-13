#!/usr/bin/env bash
# commitprof.sh SERVER_BIN CLIENT_BIN TREE W OUTPREFIX: destination CPU of directory sync commits.
# Fresh store; one fresh sync (profiled), then identical reruns for 15 s (profiled), then a 5%-edited
# tree (profiled). Server CPU from /proc, profiles via the pprof shim (DF86_PPROF). Loopback only.
set -u
SB=$1 CB=$2 TREE=$3 W=$4 OUT=$5
S3=${S3TOOL:?}; AK=AKDF88PROF00001 SK=df88profsecretkey000000000000000000000
rm -rf "$W/store" "$W/tree"; mkdir -p "$W"; cp -a "$TREE" "$W/tree"
DF86_PPROF=127.0.0.1:16060 "$SB" serve -store "$W/store" -addr 127.0.0.1:19490 -access-key $AK -secret-key $SK -region us-east-1 >"$W/srv.log" 2>&1 & sp=$!
for _ in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:19490/ && break; sleep 0.05; done
"$S3" -endpoint http://127.0.0.1:19490 -ak $AK -sk $SK mkbucket b >/dev/null
cpu() { awk '{print $14+$15}' /proc/$sp/stat; }
run() { "$CB" sync -endpoint http://127.0.0.1:19490 -access-key $AK -secret-key $SK -region us-east-1 "$W/tree" s3://b/s/ >/dev/null 2>&1; }
phase() { # NAME SECONDS CMD...
  local name=$1 secs=$2; shift 2
  curl -s -o "$OUT.$name.pprof" "http://127.0.0.1:16060/debug/pprof/profile?seconds=$secs" & cp=$!
  sleep 0.2; local c0=$(cpu) t0=$(date +%s.%N) n=0
  local end=$(echo "$(date +%s.%N) + $secs - 1" | bc)
  while :; do "$@"; n=$((n+1)); [ "$(echo "$(date +%s.%N) < $end" | bc)" = 1 ] && [ "$name" = ident ] || break; done
  local c1=$(cpu) t1=$(date +%s.%N); wait $cp
  ok=$("$S3" -endpoint http://127.0.0.1:19490 -ak $AK -sk $SK check "$W/tree" b s >/dev/null 2>&1 && echo ok || echo FAIL)
  echo "{\"server\":\"$(basename $SB)\",\"phase\":\"$name\",\"runs\":$n,\"srv_cpu_s_per_run\":$(echo "scale=3; ($c1-$c0)/100/$n" | bc),\"wall_s_per_run\":$(echo "scale=3; ($t1-$t0)/$n" | bc),\"check\":\"$ok\"}" | tee -a "$OUT.jsonl"
}
phase fresh 20 run
phase ident 15 run
"$S3" mutate "$W/tree" 5 88 >/dev/null
phase changed 15 run
kill $sp; wait $sp 2>/dev/null
