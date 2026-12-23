#!/bin/bash
# held2.sh: held-out lifecycles in process, all families in one store, four at a time; every line of out/h3 is one run
export S=${S:?}; H=$(ls -d $S/c/H/*/ | sed 's#/$##' | paste -sd,); cd $S; A='{"Profile":"archive"}'; export H
{ echo 'k3|DF152_KEEP=3|pin|{}'; echo 'k3|DF152_KEEP=3|new|{}'; echo "arch|DF152_KEEP=3|pin|$A"; echo "arch|DF152_KEEP=3|new|$A"
  echo 'k1|DF152_KEEP=1|pin|{}'; echo 'k1|DF152_KEEP=1|new|{}'; echo 'imp|DF152_IMPORT=1|pin|{}'; echo 'imp|DF152_IMPORT=1|new|{}'; } |
 xargs -P4 -d'\n' -n1 bash -c 'IFS="|" read -r n e b p <<< "$0"; a=$b; [ $b = pin ] && a=0pin; timeout 1500 lab/life.sh out/h3-$n "$b|$p|$a" -- "$e GOMAXPROCS=1;$H" > /dev/null 2>&1'
echo DONE > out/h3.done
