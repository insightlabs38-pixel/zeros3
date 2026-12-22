#!/bin/bash
# tr.sh STORE TRACES ROUNDS arm...: interleaved trace runs; the best round of every figure. arm = name[:ENV=V,...]
S=${S:?scratch directory}; st=$1 tr=$2 n=$3; shift 3; O=$(mktemp $S/w/tr.XXXX)
for r in $(seq $n); do for a in "$@"; do b=${a%%:*}; e=${a#*:}; [ "$e" = "$a" ] && e=; env ${e//,/ } DF134_STORE=$S/stores/$st DF134_TRACES=${tr/all/} $S/bin/lab-$b -test.run TestDF134Traces 2>&1 | grep -vE '^(PASS|ok)' | sed "s/^/$a\t/" >> $O; done; done
python3 -I - $O "$@" <<'P'
import sys,collections,re
f,*arms=sys.argv[1:]; d=collections.OrderedDict()
for l in open(f):
    p=l.rstrip('\n').split('\t')
    if len(p)<5 or p[1]!='TRACE': print(l,end=''); continue
    kv={k:v for k,v in (x.split('=',1) for x in p[3:] if '=' in x)}
    d.setdefault(p[2],collections.defaultdict(list))[p[0]].append(kv)
for t,v in d.items():
    b=None
    for a in arms:
        g=lambda k:min(float(x[k]) for x in v[a])
        r=[g(k) for k in('ms','cpu','p50','p90','p99','late50','allocMB','progMB','pieceMB')]
        b=b or r
        print('%-11s %-28s ms %6.0f (%.2f) cpu %6.0f (%.2f) p50 %.3f p90 %.3f p99 %.3f alloc %5.0f prog %4.1f piece %4.0f %s'%(t,a,r[0],r[0]/b[0],r[1],r[1]/b[1],r[2],r[3],r[4],r[6],r[7],r[8],v[a][0].get('X','')))
P
