#!/bin/bash
# bqueue.sh FAMILY...: reconstruction-locality arms, sequential: placement off/on x arrival/recon layout, each run
# ending with current-object fragmentation and cold reads of current objects and retained historical versions.
SP=${DF117_WORK:?set DF117_WORK}
D=$SP/data
END="frag:end,cold:60:end,histcold:60:end"
for f in "$@"; do
  case $f in
  exm) MAN=$D/express/manifest.tsv; SCR="loop:906:tick:168h;migrate;passN:2;prune:3,$END" ;;
  co2) MAN=$D/co2/manifest.tsv; SCR="loop:2288:tick:24h;passN:2;prune:3,$END" ;;
  req) MAN=$D/requests/manifest.tsv; SCR="loop:828:tick:168h;passN:2;prune:3,$END" ;;
  esac
  for arm in off:arrival on:arrival on:recon off:recon; do
    p=${arm%:*}; lay=${arm#*:}; pl=0; [ $p = on ] && pl=1
    $SP/code/run.sh $SP/lab-new8.test b-$f-$p-$lay $MAN "$SCR" DF117_PLACE=$pl DF117_LAYOUT=$lay > /dev/null
    echo "$(date -u +%H:%M:%S) $f $arm"
  done
done
