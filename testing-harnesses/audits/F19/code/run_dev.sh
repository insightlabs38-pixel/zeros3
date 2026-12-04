#!/bin/sh
# F19 dev screen: each lane replays the dev trace in process (per-epoch snapshots), then its final store is drained
# CDC-only and with optimize (read-back exactness after both), then each snapshot is drained CDC-only (time series).
set -u
C=/home/user/wt/audit/testing-harnesses/audits/F19/code
R=${R:-/home/user/run/dev}; RAW=${RAW:-/home/user/wt/audit/testing-harnesses/audits/F19/raw}
BIN=/home/user/bin/zeros3-df32; T=${T:-/home/user/bin/zeros3-f19.test}
TRACE=${TRACE:-/home/user/corpus/trace-dev.tsv}; SPLIT=${SPLIT:-dev}; TAG=${TAG:-dev}
mkdir -p "$R" "$RAW"
for L in ${LANES:-cdc ard fwd epoch}; do
  rm -rf "$R/st-$L" "$R/snap-$L"; mkdir -p "$R/snap-$L"
  A=$L; GATE=""
  case $L in ardg) A=ard; GATE=${GATEV:-0.05};; ardstarg) A=ardstar; GATE=${GATEV:-0.05};; esac
  echo "$(date -u +%T) trace $L"
  F19_ACTION=$A F19_GATE=$GATE F19_TRACE=$TRACE F19_CORPUS=/home/user/corpus F19_SPLIT=$SPLIT F19_STORE=$R/st-$L F19_LANE=$L F19_OUT=$RAW/trace-$TAG.jsonl \
    F19_SNAP=$R/snap-$L GOGC=25 $T -test.run '^TestF19Trace$' -test.count=1 -test.timeout 0 > "$R/trace-$L.log" 2>&1 || echo "trace $L FAILED"
  for M in noopt full; do
    echo "$(date -u +%T) drain $L $M"
    F19_READTEST=$T F19_TRACE=$TRACE python3 -I $C/drain.py $BIN "$R/st-$L" "$R/w-$L-$M" $RAW/drain-$TAG.jsonl "$L" $M || echo "drain $L $M FAILED"
  done
  for S in "$R/snap-$L"/e*; do
    python3 -I $C/drain.py $BIN "$S" "$R/w-$L-snap" $RAW/series-$TAG.jsonl "$L:$(basename $S)" noopt || echo "snap $S FAILED"
  done
  rm -rf "$R/snap-$L"
done
echo "$(date -u +%T) done"
