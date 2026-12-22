#!/bin/bash
# rdab.sh ROUNDS bin1=store1 bin2=store2 ... : interleaved process runs of TestRd; merged by arm
S=$(dirname $(readlink -f $0)); n=$1; shift; rm -f $S/w/rdab.*; for r in $(seq $n); do i=0; for a in "$@"; do i=$((i+1)); STORES=${a#*=} $S/bin/${a%%=*}.test -test.run TestRd | grep n= | sed "s/^/$i:${a%%=*} /" >> $S/w/rdab.txt; done; done
python3 -I - $S/w/rdab.txt <<'P'
import sys,re,collections
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
    m=re.match(r'(\S+)\s+(\d+) \S+\s+n=\d+ p50 (\S+) p90 (\S+) p99 (\S+) ms cpu (\S+)',l); d[(int(m[2]),m[1])].append(tuple(map(float,m.groups()[2:])))
for k in sorted(d): v=d[k]; print('%8d %-10s p50 %.2f p90 %.2f p99 %.1f cpu %.2f (min of %d); cpu runs %s'%(k[0],k[1],*(min(x[i] for x in v) for i in range(4)),len(v),' '.join('%.2f'%x[3] for x in v)))
P
