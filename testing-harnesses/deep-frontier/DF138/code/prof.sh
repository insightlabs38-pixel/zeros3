#!/bin/bash
# prof.sh SET FAMILY ARM:TREE... : CPU profile of the append lifecycle
S=/tmp/claude-0/-home-user-zeros3/917c5a9c-b236-53c4-9815-bc988c4b9009/scratchpad; set=$1 f=$2; shift 2
for a in "$@"; do n=${a%:*}; (cd $S/${a#*:}; mkdir -p $S/out/prof; TMPDIR=$S/tmp GOMAXPROCS=2 DF129_DIRS=$S/c/$set DF129_FAMS=$f DF129_SCEN=append DF129_KEEP=3 DF129_OUT=$S/out/prof/$n.jsonl $S/$n.test -test.run '^TestDF129Life$' -test.cpuprofile $S/out/prof/cpu.$f.$n > $S/out/prof/log.$n 2>&1 || tail -2 $S/out/prof/log.$n; go tool pprof -top -cum $S/$n.test $S/out/prof/cpu.$f.$n 2>/dev/null > $S/out/prof/top.$f.$n) & done; wait
