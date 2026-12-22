#!/bin/bash
S=/tmp/claude-0/s/406085757829/scratchpad; X=$S/dl/x; O=$1 C=$2; shift 2
for a in "$@"; do case $a in
 rustfs) sys=rustfs bin=$X/rustfs110/rustfs f=;; versitygw) sys=versitygw bin=$(ls $X/vgw/*/versitygw) f=;;
 *) sys=zeros3 bin=$S/bin/zeros3-$a f=;; esac
 $S/bin/s3panel -lane serve -sys $sys -bin $bin -arm $a $f $EXTRA -work $S/w/serve -out $O -corpus $C > $S/w/serve.out 2>&1 || { echo "$a FAILED"; tail -c 400 $S/w/serve.out; }
 echo "$a done $(date +%T)"
done
