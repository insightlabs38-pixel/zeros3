#!/bin/bash
# run_life.sh OUT CORPUS ARM... : lifecycle lane, one arm at a time, in the order given
S=/tmp/claude-0/s/406085757829/scratchpad; X=$S/dl/x; O=$1 C=$2; shift 2
for a in "$@"; do case $a in
 rustfs) sys=rustfs bin=$X/rustfs110/rustfs f=;; versitygw) sys=versitygw bin=$(ls $X/vgw/*/versitygw) f=;;
 *-off) sys=zeros3 bin=$S/bin/zeros3-${a%-off} f=;; *) sys=zeros3 bin=$S/bin/zeros3-$a f=-online;; esac
 $S/bin/s3panel -lane life -sys $sys -bin $bin -arm $a $f $EXTRA -work $S/w/life -out $O -corpus $C > $S/w/life.out 2>&1 || { echo "$a FAILED"; tail -c 400 $S/w/life.out; }
 echo "$a done $(date +%T)"
done
