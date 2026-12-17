import sys
def load(f, sel):
    packs={}
    for l in open(f):
        x=l.rstrip('\n').split('\t')
        if x[0]=='R' and sel(x[1]):
            packs.setdefault(x[1],[]).append(x)
    return packs
def seqs(f, sel, kind='C'):
    p=load(f,sel)
    return sorted(([r[3] for r in v if r[7]==kind] for v in p.values()), key=len, reverse=True), p
for a,b in zip(sys.argv[1::2], sys.argv[2::2]):
    for stage,sel,fa,fb in (('maint',lambda n:True,a+'.maint',b+'.maint'),('cold',lambda n:'cold' in n,a,b)):
        sa,pa=seqs(fa,sel); sb,pb=seqs(fb,sel)
        out=[]
        for x,y in zip(sa,sb):
            fd=next((i for i,(u,v) in enumerate(zip(x,y)) if u!=v), None)
            out.append(f'len {len(x)}/{len(y)} setdiff {len(set(x)^set(y))} firstdiff {fd} sameorder-as-set {sorted(x)==sorted(y) and x==y}')
        # concatenated order (ignoring split) by sorted pack name
        ca=[r for v in sa for r in v]; cb=[r for v in sb for r in v]
        print(a.split('/')[-1], b.split('/')[-1], stage, '|', ' ; '.join(out))
