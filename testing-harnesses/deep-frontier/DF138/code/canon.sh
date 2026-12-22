#!/bin/bash
# canon.sh SCEN FAMILY... : canonical bytes of both arms' kept stores, one line per family
S=/tmp/claude-0/-home-user-zeros3/917c5a9c-b236-53c4-9815-bc988c4b9009/scratchpad; sc=$1; shift; cd $S/t138
for f in "$@"; do l=$l,$S/st/base-$sc-$f,$S/st/new-$sc-$f; done
DF138_STORES=${l#,} timeout 280 $S/new.test -test.run '^TestDF138Canon$' -test.v | grep canonical | sed 's/  */ /g' | awk -v sc=$sc '{split($1,a,"-"); n=$1; sub(/^[a-z]*-[a-z0-9]*-/,"",n); v[a[1]" "n]=$3; if(a[1]=="new"){b=v["base "n]; printf "%-10s %-18s %6d -> %6d KB  %+.1f%%   deltas+blocks %s\n",sc,n,b,$3,100*($3/b-1),$0 }}' | sed 's/canonical.*pieces of/pieces of/; s/new-[a-z0-9]*-[a-z-]* //'
