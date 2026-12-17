#!/bin/bash
# queue.sh: interleaved ABBA rounds, base vs new placement, one run at a time.
SP=${DF117_WORK:?set DF117_WORK: data/ (fetch40.py output), runs/, stores/, lab-*.test}
D=$SP/data
fam() {
  case $1 in
  exm) MAN=$D/express/manifest.tsv; K=3; SCR="loop:906:tick:168h;migrate;passN:2;prune:3" ;;
  req) MAN=$D/requests/manifest.tsv; K=3; SCR="loop:828:tick:168h;passN:2;prune:3" ;;
  fla) MAN=$D/flask/manifest.tsv; K=3; SCR="loop:868:tick:168h;passN:2;prune:3" ;;
  co2) MAN=$D/co2/manifest.tsv; K=3; SCR="loop:$CO2L:tick:24h;passN:2;prune:3" ;;
  zipf) MAN=synth:zipf:4000:30000:7331:0.8:15; K=2; SCR="loop:40:tick:24h;passN:2;prune:2,snap,loop:50:tick:24h;passN:2;prune:2,delburst:4,loop:60:tick:24h;passN:2;prune:2,dropsnap,loop:150:tick:24h;passN:2;prune:2" ;;
  esac
}
CO2L=$(awk -F'\t' 'NR==1{a=$7} {b=$7} END{printf "%d", int((b-a)/86400)+2}' $D/co2/manifest.tsv)
for f in "$@"; do
  fam $f
  for run in base:1 new:1 new:2 base:2; do
    arm=${run%:*}; r=${run#*:}
    KEEP=$K $SP/code/run.sh $SP/lab-$arm.test $f-$arm-$r $MAN "$SCR" DF117_PLACE=1 > /dev/null
    echo "$(date -u +%H:%M:%S) $f $arm $r done"
  done
done
