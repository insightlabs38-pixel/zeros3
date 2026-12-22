#!/bin/bash
# life.sh ARM(=binary $S/ARM.test) SET SCEN KEEP TAG FAMILY... : one family per process, P (3) at a time
S=/tmp/claude-0/-home-user-zeros3/917c5a9c-b236-53c4-9815-bc988c4b9009/scratchpad; arm=$1 set=$2 scen=$3 keep=$4 tag=$5; shift 5
mkdir -p $S/out/$tag $S/st
printf '%s\n' "$@" | xargs -P${P:-3} -I{} bash -c "cd $S/${TREE:-ro135}; o=$S/out/$tag/$arm-$scen$keep-{}; rm -rf \$o; mkdir -p \$o; TMPDIR=$S/tmp GOMAXPROCS=2 DF129_ARM=$arm DF129_DIRS=$S/c/$set DF129_FAMS={} DF129_SCEN=$scen DF129_KEEP=$keep DF129_READS=${READS-model} DF138_QUIET=1 DF129_OUT=\$o/life.jsonl DF138_DUMP=\$o DF138_STORE=$S/st/$arm-$scen$keep-{} timeout 1700 $S/${BIN:-$arm}.test -test.run '^TestDF129Life\$' -test.timeout 0 > \$o/log 2>&1; echo $arm {} \$? \$(tail -1 \$o/log | cut -c1-200)"
