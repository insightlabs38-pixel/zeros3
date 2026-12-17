#!/bin/bash
# abimport.sh OUT: interleaved base/cand/base(A-A) import economics (lab0 = base, lab1 = candidate builds of mklab.sh).
S=${S:-/tmp/df105}  # scratch: lab builds (mklab.sh $S/labN) and fixtures; OUT=$1; : > $OUT
for rep in 1 2 3; do for cell in "dev 1" "dev 0" "held 1"; do set -- $cell; for f in 0 500 2000; do
  for arm in base:lab0 cand:lab1 aa:lab0; do
    (cd $S/${arm#*:} && DF105_NS=$1 DF105_BASE=$2 DF105_FLUSH_US=$f ./lab.test -test.run '^TestDF105LabImport$' -test.count=1 -test.timeout 30m 2>&1 \
      | grep '^DF105IMPORT' | sed "s/^DF105IMPORT /{\"arm\":\"${arm%%:*}\",\"rep\":$rep,\"r\":/; s/\$/}/" >> $OUT)
  done; done; done; done
