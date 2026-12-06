from pathlib import Path
from statistics import median
import collections,sys
raw=Path(sys.argv[1])
E={}
for l in (raw/'encoded.log').read_text().splitlines():
    if l.startswith('GATE92\t'):
        _,split,fam,name,offset,mode,*nums=l.split('\t')
        key=(split,fam,name,int(offset),mode)
        assert key not in E
        E[key]=tuple(map(int,nums))
assert set(k[-1] for k in E)=={'stock','match','half','oracle'}
pieces={k[:4] for k in E}
assert len(E)==len(pieces)*4
print("split family method samples logical_B stored_B delta_B improved worse native_tries rescued gate_calls total_encode_ms compare_decode_ms paired_encode_t")
for split,fam in sorted({k[:2] for k in pieces}|{(k[0],'ALL') for k in pieces}):
    keys=sorted(k for k in pieces if k[0]==split and (fam=='ALL' or k[1]==fam))
    a=[E[k+('stock',)] for k in keys]
    for mode in ('stock','match','half','oracle'):
        b=[E[k+(mode,)] for k in keys]
        assert all(x[0]==y[0] for x,y in zip(a,b))
        inp,stored,_,ns,dec,gates,tries,rescued=map(sum,zip(*b))
        deltas=[y[1]-x[1] for x,y in zip(a,b)]
        ratio=median(y[3]/x[3] for x,y in zip(a,b))
        print(split,fam,mode,len(keys),inp,stored,sum(deltas),sum(x<0 for x in deltas),sum(x>0 for x in deltas),
              tries,rescued,gates,f'{ns/1e6:.2f}',f'{dec/1e6:.2f}',f'{ratio:.3f}')
if (raw/'admission.log').exists():
    a=collections.defaultdict(list)
    for l in (raw/'admission.log').read_text().splitlines():
        if l.startswith('ADMIT92\t'):
            _,split,fam,name,off,n,stored,front,tail,repm,full=l.split('\t')
            v=(int(n),int(stored),front=='true',tail=='true',repm=='true',full=='true')
            a[split,fam].append(v)
            a[split,'ALL'].append(v)
    print("outer_admission split family mode samples useful missed_useful missed_useful_B admitted_unhelpful")
    for (split,fam),rows in sorted(a.items()):
        for mode,pred in [('prefix',lambda a,b,c,d:a),('prefix-or-tail',lambda a,b,c,d:a or b),
                          ('prefix-or-repeat',lambda a,b,c,d:a or c),('prefix-or-full-repeat',lambda a,b,c,d:a or d)]:
            useful=[(n,s,pred(*f)) for n,s,*f in rows if 16*s<=15*n]
            waste=sum(pred(*f) for n,s,*f in rows if 16*s>15*n)
            missing=[n-s for n,s,ok in useful if not ok]
            print(split,fam,mode,len(rows),len(useful),len(missing),sum(missing),waste)
