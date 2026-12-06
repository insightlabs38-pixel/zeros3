#!/bin/bash
# DF42 frozen h42 run (FROZEN.md). Sequential; nothing else on the host.
set -u
W=/tmp/claude-0/-home-user-zeros3/84368727-89bb-5581-a385-37db101b7585/scratchpad/w
C=$W/panel/h42
OUT=$W/raw42
FAMS=hb-bin,hb-ver,hz-swc,ht-ts,hv-vue,hc-npm,hc-rnd
panel() { # arm rep lanes fams scratch
  env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY DF36_CORPUS=$C DF36_FX=$W/fx42 DF36_SCRATCH=$5 DF36_BIN=$W/zeros3-inc \
    DF36_OUT=$OUT/panel.jsonl DF36_VARIANT=$1 DF36_KEEP=1 DF36_FAMILIES=$4 DF36_LANES=$3 \
    $W/${1}42.test -test.run '^TestDF36Panel$' -test.timeout 0 > $OUT/panel-$1-$2-$3.log 2>&1 || echo "PANEL FAIL $1 $2 $3"
}
date -u +"%T panel inc 1"; panel inc 1 opt $FAMS $W/lane42; panel inc 1 remote hb-ver $W/lane42r
for rep in 1 2 3 4; do
  for f in hb-bin hb-ver hz-swc ht-ts hv-vue hc-npm hc-rnd; do
    for v in $( [ $((rep%2)) = 1 ] && echo "inc cand" || echo "cand inc" ); do
      DF42_STORE=$W/lane42/df36-$f-opt DF42_N=300 DF42_TAG=$v/$f/$rep DF42_OUT=$OUT/attr.jsonl \
        $W/${v}42.test -test.run TestDF42Attr -test.timeout 0 > $OUT/attr-$v-$f-$rep.log 2>&1 || echo "ATTR FAIL $v $f $rep"
    done
  done
  date -u +"%T attr rep $rep done"
done
date -u +"%T panel cand 1"; panel cand 1 opt $FAMS $W/lane42b; panel cand 1 remote hb-ver $W/lane42r
date -u +"%T panel cand 2"; panel cand 2 opt $FAMS $W/lane42b; panel cand 2 remote hb-ver $W/lane42r
date -u +"%T panel inc 2"; panel inc 2 opt $FAMS $W/lane42b; panel inc 2 remote hb-ver $W/lane42r
date -u +"%T done"
