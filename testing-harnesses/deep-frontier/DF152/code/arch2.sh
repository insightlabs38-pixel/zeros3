#!/bin/bash
# arch2.sh: the archive scenario again on the final engine, two runs per arm, stores kept for reads
export S=${S:?}; H=$(ls -d $S/c/H/*/ | sed 's#/$##' | paste -sd,); cd $S; export H; n=$(date +%s)
printf 'pin|0pin|1\nfin|new|1\npin|0pin|2\nfin|new|2\n' | xargs -P4 -n1 bash -c 'IFS="|" read -r b a k <<< "$0"; lab/life.sh out/h4-arch "$b|{\"Profile\":\"archive\"}|$a" -- "DF152_KEEP=3 DF152_STORE=$S/st/h4-'$n'-$b$k GOMAXPROCS=1;$H" > /dev/null 2>&1'
DF152_STORES=pin=$S/st/h4-$n-pin1,new=$S/st/h4-$n-fin1 TMPDIR=$S/tmp bin/fin.test -test.run '^TestDF152Read$' -test.timeout 0 > out/h4-reads.txt 2>&1; echo DONE > out/h4.done
