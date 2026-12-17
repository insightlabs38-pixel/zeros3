#!/usr/bin/env bash
# confirm.sh OUT BASE CAND CAND2: DF80's confirmation run on an untouched set
# (W, SET and ports from the environment). Variants interleave per lane:
# base, cand and cand2 (a byte-identical copy of cand: the A/A noise control).
set -u
HERE=$(cd "$(dirname "$0")" && pwd); OUT=$1 B=$2 C=$3 C2=$4
V="base=$B cand=$C aa=$C2"
REPS=${REPS:-3} LANES="recall verifydeep tiermove" PFX=cs $HERE/screen.sh $OUT.scan.jsonl $V
REPS=${REPS_FG:-2} LANES="whole sparse clustered range" PFX=cf $HERE/screen.sh $OUT.fg.jsonl $V
# Offloaded bytes over the caches: verify -deep's whole-object pass refetches.
ZEROS3_REMOTE_CACHE_MIB=8 ZEROS3_REMOTE_DISK_CACHE_MIB=8 REPS=${REPS:-3} REGIMES="2:1000 80:100 80:1000" LANES=verifydeep PFX=cv $HERE/screen.sh $OUT.small.jsonl $V
# Unaffected: local (never offloaded) whole reads.
SNAP=cold REPS=${REPS:-3} REGIMES="2:1000" LANES=whole PFX=cl $HERE/screen.sh $OUT.local.jsonl $V
