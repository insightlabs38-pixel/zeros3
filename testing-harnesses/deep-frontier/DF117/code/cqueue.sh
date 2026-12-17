#!/bin/bash
# cqueue.sh FAMILY...: migration-policy arms (one run each, sequential): incumbent placement (lab-new4: no quiet
# rule in placement passes), quiet rule (lab-new6, MINMIS 0), quiet + min misplaced 25 / 50, no placement.
SP=${DF117_WORK:?set DF117_WORK}
D=$SP/data
for f in "$@"; do
  case $f in
  ex) MAN=$D/express/manifest.tsv; SCR="loop:906:tick:168h;passN:2;prune:3,census" ;;
  req) MAN=$D/requests/manifest.tsv; SCR="loop:828:tick:168h;passN:2;prune:3,census" ;;
  fla) MAN=$D/flask/manifest.tsv; SCR="loop:868:tick:168h;passN:2;prune:3,census" ;;
  esac
  $SP/code/run.sh $SP/lab-new4.test c-$f-inc $MAN "$SCR" DF117_PLACE=1 > /dev/null
  $SP/code/run.sh $SP/lab-new6.test c-$f-q0 $MAN "$SCR" DF117_PLACE=1 DF117_MINMIS=0 > /dev/null
  $SP/code/run.sh $SP/lab-new6.test c-$f-q25 $MAN "$SCR" DF117_PLACE=1 DF117_MINMIS=25 > /dev/null
  $SP/code/run.sh $SP/lab-new6.test c-$f-q50 $MAN "$SCR" DF117_PLACE=1 DF117_MINMIS=50 > /dev/null
  $SP/code/run.sh $SP/lab-new6.test c-$f-off $MAN "$SCR" DF117_PLACE=0 > /dev/null
  echo "$(date -u +%H:%M:%S) $f done"
done
