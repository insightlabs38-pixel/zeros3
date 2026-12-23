#!/bin/bash
# prof.sh ARM STORE KEY LEN [LINES]: profile first reads
cd $S; DF154_LEN=$4 DF154_KEY=$3 DF154_STORE=$S/st/$2 ./$1.test -test.run Prof$ -test.cpu 1 -test.cpuprofile $S/p$4.prof > $S/p$4.txt; grep us $S/p$4.txt
go tool pprof -top -cum $S/$1.test $S/p$4.prof 2>/dev/null | grep -v "runtime\.\|testing\." | tail -n +7 | head -${5:-32} | cut -c1-110
