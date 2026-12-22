#!/bin/bash
# ab.sh STORE KEYS SIZES N arm... : interleaved MAP runs of lab binaries; prints p50 and alloc per class side by side
S=$(dirname $(readlink -f $0)); st=$1 keys=$2 sizes=$3 n=$4; shift 4
rm -f $S/w/ab.*; for r in 1 2 3; do for a in "$@"; do
 DF127_STORE=$S/stores/$st DF127_KEYS=$keys DF131_SIZES=$sizes DF131_N=$n $S/bin/lab-${a%%=*} -test.run TestDF131Map -test.v 2>&1 | grep -E 'MAP|FAIL|panic' | sed "s/^/$a\t/" >> $S/w/ab.txt
done; done
python3 -I - $S/w/ab.txt "$@" <<'P'
import sys,re,collections
f,*arms=sys.argv[1:]; d=collections.defaultdict(lambda:collections.defaultdict(list))
for l in open(f):
    p=l.rstrip('\n').split('\t')
    if len(p)<9: print(l); continue
    d[(p[2],p[3],p[4],p[5])][p[0]].append((float(p[6][4:]),int(re.search(r'allocKB=(\d+)',l)[1]),int(re.search(r'progKB=(\d+)',l)[1]),int(re.search(r'pieceKB=(\d+)',l)[1]),float(p[7][4:])))
import math; g=collections.defaultdict(list)
for k,v in d.items():
    row=[]
    for a in arms:
        m=[min(x[i] for x in v[a]) for i in range(5)]; row.append(m)
    print('%-22s %-5s %6s %-5s'%k,' | '.join('%8.3f ms a%-7d p%-6d c%-7d'%tuple(m[:4]) for m in row), ' '.join('%.2fx'%(m[0]/row[0][0]) for m in row[1:]))
    for a,m in zip(arms[1:],row[1:]): g[(k[2],k[3],a)].append(math.log(m[0]/row[0][0]))
for k,v in sorted(g.items()): print('GEO',*k,'%.3f'%math.exp(sum(v)/len(v)),len(v))
P
