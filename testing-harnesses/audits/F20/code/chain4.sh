#!/bin/sh
# F20 chain 4: research patch 4 (value-ranked eviction under budget) on the dev trace, after chain 3 has finished
# (no timed lane overlaps another CPU-heavy step). Prediction frozen in DECISIONS.md D10 before these lanes ran.
F=/home/user/f20; O=$F/raw/lanes4; mkdir -p $O
while pgrep -f 'code/chain3.sh' > /dev/null; do sleep 15; done
git -C /home/user/wt/eng4 checkout -q --detach a33a2c82 && (cd /home/user/wt/eng4 && go build -o $F/bin4/e0 .) || { echo build4 failed; exit 1; }
cp $F/bin3/f20apply.test $F/bin3/f19read.test $F/bin4/
printf 'e0\t%s\ta33a2c82\n' "$(sha256sum $F/bin4/e0 | cut -c1-16)" > $F/raw/builds-v4.tsv
export F20_BIN=$F/bin4
T=$F/corpus/trace-dev.tsv
L(){ n=$1; shift; s=$(date +%s); python3 -I $F/code/run_lane.py "$n" "$O" "$T" $F/corpus dev "$@"; echo "$n $(( $(date +%s)-s ))s"; }
L s4-b8 "0-23:e0" ZEROS3_PLAN_CACHE=8
L s4-b8-value "0-23:e0" ZEROS3_PLAN_CACHE=8 ZEROS3_F20_EVICT=value
L s4-b16 "0-23:e0" ZEROS3_PLAN_CACHE=16
L s4-b16-value "0-23:e0" ZEROS3_PLAN_CACHE=16 ZEROS3_F20_EVICT=value
$F/code/verify_lanes.sh $O $T s4-b8 s4-b8-value s4-b16 s4-b16-value > $F/raw/verify_4.log 2>&1
echo chain4 done
