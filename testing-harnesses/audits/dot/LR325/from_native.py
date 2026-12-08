#!/usr/bin/env python3
import pathlib,sys,importlib.util,hashlib
p=pathlib.Path(__file__).resolve().parents[1]/'lr322'/'build.py'
m=importlib.util.module_from_spec(spec:=importlib.util.spec_from_file_location('bounded',p))
spec.loader.exec_module(m)
src,dst=map(pathlib.Path,sys.argv[1:])
rows=[]
for line in (src/'index.tsv').read_text().splitlines():
    f=line.split('\t')
    if len(f)<3 or f[0]!='root':continue
    name=f[1]
    assert len(name)==64 and all(x in '0123456789abcdef' for x in name)
    p=src/'root'/name
    b=p.read_bytes()
    assert hashlib.sha256(b).hexdigest()==name and len(b)==int(f[2])
    rows.append((name,b))
m.materialize(dst,sorted(rows))
