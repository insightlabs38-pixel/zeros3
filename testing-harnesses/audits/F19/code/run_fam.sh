#!/bin/sh
# F19 per-family cost map: the dev trace filtered to one family group, replayed per lane in a store of its own
# (exact attribution: no other family shares the store), drained CDC-only and with optimize, read back.
set -u
C=/home/user/wt/audit/testing-harnesses/audits/F19/code
R=${R:-/home/user/run/fam}; RAW=${RAW:-/home/user/wt/audit/testing-harnesses/audits/F19/raw}
BIN=/home/user/bin/zeros3-df32; T=/home/user/bin/zeros3-f19b.test
SRC=${TRACE:-/home/user/corpus/trace-dev.tsv}; SPLIT=${SPLIT:-dev}; TAG=${TAG:-dev}
mkdir -p "$R" "$RAW"
for G in ${GROUPS_:-ts-js esb-elf mime-json npmA ctl}; do
  case $G in ctl) PAT='^(rnd|small|tgz)$';; *) PAT="^$G\$";; esac
  awk -F'\t' -v p="$PAT" 'NR==1 || $5 ~ p' "$SRC" > "$R/trace-$G.tsv"
  for L in ${LANES:-cdc ard ardstar fwd epoch}; do
    A=$L; GATE=""
    case $L in ardg) A=ard; GATE=${GATEV:-0.05};; ardstarg) A=ardstar; GATE=${GATEV:-0.05};; esac
    echo "$(date -u +%T) $G $L"
    F19_TRACE=$R/trace-$G.tsv F19_CORPUS=/home/user/corpus F19_SPLIT=$SPLIT F19_STORE=$R/st F19_LANE="$G:$L" F19_ACTION=$A F19_GATE=$GATE \
      F19_OUT=$RAW/fam-trace-$TAG.jsonl GOGC=25 $T -test.run '^TestF19Trace$' -test.count=1 -test.timeout 0 > "$R/trace.log" 2>&1 || echo "trace $G $L FAILED"
    for M in noopt full; do
      F19_READTEST=$T F19_TRACE=$R/trace-$G.tsv python3 -I $C/drain.py $BIN "$R/st" "$R/w" $RAW/fam-drain-$TAG.jsonl "$G:$L" $M || echo "drain $G $L $M FAILED"
    done
  done
done
rm -rf "$R/st" "$R/w"
echo "$(date -u +%T) done"
