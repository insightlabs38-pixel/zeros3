#!/usr/bin/env python3
import pathlib,sys,json,hashlib,importlib.util,collections
r=pathlib.Path(__file__).resolve().parents[1]
sp=importlib.util.spec_from_file_location('component',r/'lr321'/'group.py')
m=importlib.util.module_from_spec(sp);sp.loader.exec_module(m)
def groups(rows,refs,data):
    unseen=set(rows)
    while unseen:
        u=min(unseen);unseen.remove(u);g=[u];hot=set(refs[u])
        while unseen and len(g)<8:
            k=max(unseen,key=lambda i:(sum(len(data[d]) for d in hot.intersection(refs[i])),-i))
            if not hot.intersection(refs[k]):break
            unseen.remove(k);g.append(k);hot.update(refs[k])
        yield g
def dictionary(rows, refs,data,cap,eligible=None):
    counter=collections.Counter()
    for i in rows:counter.update(iter(refs[i]))
    keys=sorted((k for k,v in counter.items() if v>=2 and (eligible is None or k in eligible)),key=lambda k:(-(counter[k]-1)*len(data[k]),k))
    picked=set();remaining=cap
    for k in keys:
        if len(data[k])<=remaining:picked.add(k);remaining-=len(data[k])
    return b''.join(data[k] for k in counter if k in picked)
src,manifest,dst=map(pathlib.Path,sys.argv[1:])
last={}
for l in manifest.read_text().splitlines():
    name,v,_,_,h,_=l.split('\t')
    v=int(v)
    if name not in last or v>last[name][0]:last[name]=(v,h)
live_sha=set(h for v,h in last.values())
dst.mkdir();(dst/'roots').mkdir()
refs=[];payload={}; live=set()
for line in (src/'corp.tsv').read_text().splitlines():
    i,name,n,h=line.split('\t');i=int(i)
    b=(src/'roots'/str(i)).read_bytes();assert len(b)==int(n) and hashlib.sha256(b).hexdigest()==h
    (dst/'roots'/str(i)).write_bytes(b)
    if h in live_sha:live.add(i)
    ks={}
    for chunk in m.pieces(b):
        d=hashlib.sha256(chunk).digest();payload.setdefault(d,chunk);ks[d]=1
    refs.append(ks)
all_roots=set(range(len(refs)))
assert live and all_roots-live
living_chunks=frozenset().union(*(set(refs[i]) for i in live))
g=list(groups(all_roots,refs,payload))
l=list(groups(live,refs,payload))+list(groups(all_roots-live,refs,payload))
variants=[]
for name,layout,cap,cover in [('plain',[[i] for i in sorted(all_roots)],0,None),('mixed',g,65536,None),('separated',l,65536,None),('mixed-live-cover',g,65536,living_chunks)]:
    rows=[]
    for j,inds in enumerate(layout):
        fn=f'{name}-{j}.dict'
        (dst/fn).write_bytes(dictionary(inds,refs,payload,cap,cover))
        rows.append(dict(component=fn,roots=inds))
    variants.append(dict(name=name,groups=rows))
(dst/'manifest.json').write_text(json.dumps(variants))
(dst/'survivors.txt').write_text(' '.join(map(str,sorted(live)))+'\n')
