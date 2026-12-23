#!/bin/bash
# life2.sh BIN FAMILY SCEN KEEP TAG: one lifecycle in its own process, GOMAXPROCS 2; life.jsonl and rss (KiB) in $S/out/TAG/BIN-SCENKEEP-FAMILY
S=${S:?scratch directory}; o=$S/out/$5/$1-$3$4-$2; rm -rf $o; mkdir -p $o; cd $S/base
TMPDIR=$S/tmp GOMAXPROCS=2 DF129_ARM=$1 DF129_DIRS=$S/c/$2 DF129_FAMS=$2 DF129_SCEN=$3 DF129_KEEP=$4 DF129_OUT=$o/life.jsonl DF138_QUIET=1 python3 -c "
import subprocess,resource,sys
r=subprocess.run(sys.argv[1:],stdout=open('$o/log','w'),stderr=subprocess.STDOUT).returncode
print(resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss,file=open('$o/rss','w')); sys.exit(r)" $S/$1.test -test.run '^TestDF129Life$' -test.timeout 0 || echo "FAILED $*"
