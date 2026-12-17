#!/bin/sh
# DF45 frozen holdout (FROZEN.md): phase 1 prod/exe/off x3, M from rep-1 prod's final plan-cache bytes, phase 2
# val<M>/ref<M> x3. usage: holdout.sh OUT TRACE CORPUS BIN RUN
OUT=$1 TRACE=$2 CORPUS=$3 BIN=$4 RUN=$5
D=$(dirname "$0")
"$D/lanes.sh" "$OUT" "$TRACE" "$CORPUS" "$BIN" "$RUN" 3 "prod exe off" || exit 1
M=$(python3 -I -c "import json,sys
r=[json.loads(l) for l in open(sys.argv[1])][-1]
print(max(1, int(0.6*r['plancache']/(1<<20))))" "$OUT/lane-prod-r1.jsonl")
echo "M=$M" > "$OUT/budget.txt"
"$D/lanes.sh" "$OUT" "$TRACE" "$CORPUS" "$BIN" "$RUN" 3 "val$M ref$M"
