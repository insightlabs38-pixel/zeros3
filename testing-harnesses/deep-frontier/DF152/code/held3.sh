#!/bin/bash
# held3.sh: the second held-out set in process, four at a time, stores kept; then reads of the kept stores, alone
export S=${S:?}; H=$(ls -d $S/c/H2/*/ | sed 's#/$##' | paste -sd,); cd $S; A='{"Profile":"archive"}'; export H; n=$(date +%s)
{ for r in 1 2; do for b in pin final; do echo "k3|DF152_KEEP=3|$b|{}|$r"; echo "arch|DF152_KEEP=3|$b|$A|$r"; done; done; for b in pin final; do echo "k1|DF152_KEEP=1|$b|{}|1"; done; } |
 xargs -P4 -d'\n' -n1 bash -c 'IFS="|" read -r n e b p r <<< "$0"; a=new; [ $b = pin ] && a=0pin; timeout 900 lab/life.sh out/i-$n "$b|$p|$a" -- "$e DF152_STORE=$S/st/i-'$n'-$n-$b$r GOMAXPROCS=1;$H" > /dev/null 2>&1'
for k in k3 arch; do echo "== $k"; DF152_STORES=pin=$S/st/i-$n-$k-pin1,new=$S/st/i-$n-$k-final1 TMPDIR=$S/tmp bin/final.test -test.run '^TestDF152Read$' -test.timeout 0; done > out/i-reads.txt 2>&1; echo DONE > out/i.done
