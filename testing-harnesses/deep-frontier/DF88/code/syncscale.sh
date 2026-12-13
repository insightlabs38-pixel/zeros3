#!/usr/bin/env bash
# syncscale.sh CLIENT_BIN SERVER_BIN W OUT N... : directory-sync client memory vs tree size.
# Tree of N files of 512 KiB (8-9 CDC chunks each), hard links over 256 distinct random files, so the
# client holds N*~8 chunk descriptors while disk use stays at 128 MiB. Fresh store per point; sync fresh,
# then identical; peak client RSS and wall (meas.py); content checked by s3tool. CLIENT_MEMLIMIT sets the
# client's GOMEMLIMIT only. Loopback only.
set -u
CB=$1 SB=$2 W=$3 OUT=$4; shift 4
S3=${S3TOOL:?s3tool}
mkdir -p "$W"; AK=AKDF88SCALE0001 SK=df88scalesecretkey0000000000000000000000
pool="$W/pool"; if [ ! -d "$pool" ]; then mkdir -p "$pool"; for i in $(seq 0 255); do head -c 524288 /dev/urandom >"$pool/$i"; done; fi
for N in "$@"; do
  rm -rf "$W/tree" "$W/store"; mkdir -p "$W/tree"
  for i in $(seq 0 $((N-1))); do d="$W/tree/d$((i%64))"; mkdir -p "$d"; ln "$pool/$((i%256))" "$d/f$i"; done
  env -u GOMEMLIMIT "$SB" serve -store "$W/store" -addr 127.0.0.1:19480 -access-key $AK -secret-key $SK -region us-east-1 >"$W/srv.log" 2>&1 & sp=$!
  for _ in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:19480/ && break; sleep 0.05; done
  "$S3" -endpoint http://127.0.0.1:19480 -ak $AK -sk $SK mkbucket b >/dev/null
  for step in fresh ident; do
    python3 -I "$(dirname "$0")/meas.py" "$W/time" -- env ${CLIENT_MEMLIMIT:+GOMEMLIMIT=$CLIENT_MEMLIMIT} "$CB" sync -endpoint http://127.0.0.1:19480 -access-key $AK -secret-key $SK -region us-east-1 "$W/tree" s3://b/s/
    read rss wall cpu rc <"$W/time"
    ok=$("$S3" -endpoint http://127.0.0.1:19480 -ak $AK -sk $SK check "$W/tree" b s >/dev/null 2>&1 && echo ok || echo FAIL)
    echo "{\"client\":\"$(basename $CB)\",\"files\":$N,\"step\":\"$step\",\"rc\":$rc,\"rss_kb\":$rss,\"wall_s\":$wall,\"cpu_s\":$cpu,\"check\":\"$ok\",\"client_memlimit\":\"${CLIENT_MEMLIMIT:-}\"}" | tee -a "$OUT"
  done
  kill $sp; wait $sp 2>/dev/null
done
