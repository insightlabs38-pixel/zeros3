#!/usr/bin/env python3
import pathlib, sys, hashlib, json, importlib.util, shutil
root=pathlib.Path(__file__).resolve().parents[1]
m=importlib.util.module_from_spec(sp:=importlib.util.spec_from_file_location('group',root/'lr321'/'group.py'))
sp.loader.exec_module(m)
def groups(refs,data,max_group):
    unseen=set(range(len(refs)))
    while unseen:
        k=min(unseen);unseen.remove(k);cluster=[k];pivot=set(refs[k])
        while unseen and len(cluster)<max_group:
            j=max(unseen,key=lambda l:(sum(len(data[d]) for d in pivot.intersection(refs[l])),-l))
            if not pivot.intersection(refs[j]):break
            unseen.remove(j);cluster.append(j);pivot.update(refs[j])
        yield cluster
src,dst=map(pathlib.Path,sys.argv[1:]);dst.mkdir();(dst/'roots').mkdir()
refs=[];data={}
for p in sorted((src/'roots').iterdir(),key=lambda p:int(p.name)):
    b=p.read_bytes()
    (dst/'roots'/p.name).write_bytes(b)
    per={}
    for x in m.pieces(b):
        key=hashlib.sha256(x).digest();data.setdefault(key,x);per[key]=True
    refs.append(per)
f=list(range(len(refs))); results=[]
for name,domains,cap in [('group4x32',list(groups(refs,data,4)),32768),('group4x64',list(groups(refs,data,4)),65536),('group8x32',list(groups(refs,data,8)),32768),('group8x64',list(groups(refs,data,8)),65536),('global128',[f],131072),('global256',[f],262144)]:
    rows=[]
    for j,g in enumerate(domains):
        d=m.dictionary(g,refs,data,cap)
        n=f'{name}-{j}.dict';(dst/n).write_bytes(d)
        rows.append(dict(component=n,roots=g))
    results.append(dict(name=name,groups=rows))
(dst/'manifest.json').write_text(json.dumps(results))
shutil.copyfile(src/'corp.tsv',dst/'corp.tsv')
