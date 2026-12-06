import itertools, pathlib, statistics as s, sys
d=pathlib.Path(sys.argv[1])
local={}
for variant in ('verify','all'):
    f=d/f'workspace-{variant}.log'
    if not f.exists(): continue
    for l in f.read_text().splitlines():
        if l.startswith('MATCH151\t'):
            _,shape,np,rep,on,size,ns,b,a,x,y=l.split('\t')
            k=variant,shape,int(np),int(rep),on
            assert k not in local
            local[k]=tuple(map(int,[size,ns,b,a,x,y]))
if local:
    print("local variant shape #packs baseline_ns reusable_ns paired_rt baseline_bytes reusable_bytes baseline_allocs reusable_allocs decode_cap proof_cap")
    assert len(local)==160, len(local)
    for v,shape,count in sorted({k[:3] for k in local}):
        base=[local[v,shape,count,r,'false'] for r in range(10)]
        new=[local[v,shape,count,r,'true'] for r in range(10)]
        assert {p[0] for p in base+new}=={base[0][0]}
        a,b=list(map(s.median,zip(*base))),list(map(s.median,zip(*new)))
        ratio=s.median(q[1]/p[1] for p,q in zip(base,new))
        print(v,shape,count,int(a[1]),int(b[1]),f"{ratio:.3f}",int(a[2]),int(b[2]),int(a[3]),int(b[3]),int(b[4]),int(b[5]))
if (d/'cost-base-1.log').exists():
    gt={}
    for v,r in itertools.product(('base','verify','copy','all'),range(1,5)):
        for l in (d/f'cost-{v}-{r}.log').read_text().splitlines():
            if l.startswith('COST151\t'):
                _,shape,*x=l.split('\t')
                k=v,r,shape
                assert k not in gt
                gt[k]=tuple(map(int,x))
    assert len(gt)==32
    print("native shape var packs source_bytes ns median_pair B median_allocs GETs GET_bytes")
    for shape in ('many','few'):
        base=[gt['base',r,shape] for r in range(1,5)]
        for v in ('base','verify','copy','all'):
            rows=[gt[v,r,shape] for r in range(1,5)]
            assert {v[:2] for v in base+rows}=={base[0][:2]}
            a=s.median(q[2]/p[2] for p,q in zip(base,rows))
            n,z,ns,b,m,c,bs=map(s.median,zip(*rows))
            print(shape,v,int(n),int(z),int(ns),f"{a:.3f}",int(b),int(m),int(c),int(bs))
