#!/bin/bash
# ab.sh rounds bench  arm1bin:arm1store ...  -> lines "arm round result"
R=$1; B=$2; shift 2
for r in $(seq 1 $R); do
  for arm in "$@"; do
    bin=${arm%%:*}; st=${arm#*:}
    ZEROS3_DF69_STORE=$st $bin -test.run '^$' -test.bench "$B" -test.benchtime ${BT:-20x} -test.count 1 -test.benchmem 2>/dev/null | grep '^Benchmark' | sed "s|^|$(basename $bin):$(basename $st) r$r |"
  done
done
