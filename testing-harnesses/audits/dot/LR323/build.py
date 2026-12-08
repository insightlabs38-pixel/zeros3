#!/usr/bin/env python3
import collections, hashlib, pathlib, sys, json, importlib.util
root=pathlib.Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location("component",root/"lr321"/"group.py")
mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
def top(rows,refs,data,budget,exclude=frozenset()):
    count=collections.Counter()
    for i in rows: count.update(iter(refs[i]))
    rank=sorted((k for k in count if count[k]>=2 and k not in exclude),key=lambda k:(-(count[k]-1)*len(data[k]),k))
    remain=budget;chosen=set()
    for key in rank:
        if len(data[key])<=remain:chosen.add(key);remain-=len(data[key])
    return chosen,b''.join(data[k] for k in count if k in chosen)
def main():
    src,out=map(pathlib.Path,sys.argv[1:]);out.mkdir()
    paths=sorted((src/'roots').iterdir(),key=lambda p:int(p.name));data={};refs=[]
    for p in paths:
        items={}
        for c in mod.pieces(p.read_bytes()):
            key=hashlib.sha256(c).digest();data.setdefault(key,c);items[key]=True
        refs.append(items)
    domains=list(mod.cluster(refs,data))
    resolved=[]
    for prefix in (4096,8192):
        exclude,core=top(range(len(refs)),refs,data,prefix)
        corefile=out/f'core-{prefix}.dict';corefile.write_bytes(core)
        groups=[]
        for j,indices in enumerate(domains):
            _,local=top(indices,refs,data,16384-len(core),exclude)
            fn=out/f'tail-{prefix}-{j}.dict';fn.write_bytes(local)
            assert len(core)+len(local)<=16384
            groups.append(dict(roots=indices,component=fn.name))
        resolved.append(dict(name=f'core{prefix}',common=corefile.name,groups=groups))
    (out/'manifest.json').write_text(json.dumps(resolved,indent=2))
    (out/'source.txt').write_text(str(src.resolve())+'\n')
if __name__=='__main__':main()
