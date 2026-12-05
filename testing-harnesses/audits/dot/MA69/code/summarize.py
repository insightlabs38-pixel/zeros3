from collections import defaultdict
from pathlib import Path
from statistics import median
import csv,re,sys
p=Path(sys.argv[1]);w=csv.writer(sys.stdout)
variants=[('stock','combined'),('stock','stage'),('stock','norm-final'),('clip','read'),('cold-stock','unitload')]
w.writerow(['left','right','case','metric','n','left_median','right_median','paired_ratio','low','high'])
for left,right in variants:
    db=defaultdict(dict)
    for i in range(1,6):
        for k in left,right:
            f=p/f'pair-{left}-{right}-{i}-{k}.txt'
            if not f.is_file():continue
            for l in f.read_text().splitlines():
                t=l.split()
                if t and t[0].startswith('BenchmarkMA69'):
                    for x,u in zip(t[2::2],t[3::2]): db[t[0],u][i,k]=float(x)
    for (case,u),data in sorted(db.items()):
        idx=[i for i in range(1,6) if (i,left) in data and (i,right) in data]
        if not idx:continue
        a=[data[i,left] for i in idx]; b=[data[i,right] for i in idx]
        q=[y/x for x,y in zip(a,b) if x]
        w.writerow([left,right,case,u,len(idx),median(a),median(b),*([median(q),min(q),max(q)] if q else ['', '', ''])])
