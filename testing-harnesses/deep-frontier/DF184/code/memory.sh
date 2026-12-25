#!/bin/bash
# memory of idle servers after a listing of each bucket. usage: memory.sh ZEROS3 LABDIR (after TestLab184Stores)
Z=$1; D=$2; export K=kkkkkkkkkkkkkkkk S=ssssssssssssssssssssssss
g() { curl -s -o /dev/null --retry 20 --retry-connrefused --retry-delay 0 --aws-sigv4 aws:amz:us-east-1:s3 --user $K:$S "$1"; }
pss() { for p in "$@"; do awk '/^Pss_Anon/{a=$2}/^Rss/{r=$2}END{print a,r}' /proc/$p/smaps_rollup; done | awk '{a+=$1;r+=$2}END{printf "anon_kb %d rss_kb %d\n",a,r}'; }
PIDS=(); port=19300
for s in $D/own/*; do $Z serve -store $s -addr 127.0.0.1:$port -access-key $K -secret-key $S >/dev/null 2>&1 & PIDS+=($!); port=$((port+1)); done
sleep 2; port=19300; for s in $D/own/*; do g "http://127.0.0.1:$port/$(basename $s)?list-type=2"; port=$((port+1)); done
echo "own ${#PIDS[@]} servers: $(pss ${PIDS[@]})"; kill ${PIDS[@]}; wait 2>/dev/null
$Z serve -store $D/one -addr 127.0.0.1:19300 -access-key $K -secret-key $S >/dev/null 2>&1 & P=$!; sleep 1
for s in $D/own/*; do o=$(basename $s); g "http://127.0.0.1:19300/_zeros3/owner/$o/$o?list-type=2"; done; echo "one server: $(pss $P)"; kill $P; wait 2>/dev/null
