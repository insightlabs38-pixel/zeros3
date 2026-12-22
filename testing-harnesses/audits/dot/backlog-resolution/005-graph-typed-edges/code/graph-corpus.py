#!/usr/bin/env python3
import hashlib,pathlib,re,subprocess,sys
repo,out=sys.argv[1:]
out=pathlib.Path(out)
pins=['f6020da0439d4ae0cfb017bd66b943afba88cefd','410606201f1b97f87b007ecedd0cd6629031b185','acf2bf82de896654b4f975ba9620f85de9106e7e']
def extract(pin):
    s=subprocess.check_output(['git','-C',repo,'show',pin+':zeros3.go'])
    d={}
    for m in re.finditer(rb'^func(?: \(([^\n]+?)\))? (\w+)(?=\(|\[)',s,re.M):
        e=s.find(b'\n}\n',m.start())
        if e<0:continue
        name=(m[1] or b'')+b':'+m[2]
        d[name]=s[m.start():e+3]
    return d
trees=[extract(x) for x in pins]
names=set.intersection(*map(set,trees))
# Deterministic selection independent of compression result, native source
# functions that really changed and bounded sizes; no synthetic edits.
names=sorted((n for n in names if len(set(t[n] for t in trees))>1 and all(512<=len(t[n])<=65536 for t in trees)),key=lambda n:hashlib.sha256(n).digest())[:24]
assert len(names)>=12,len(names)
for v,(pin,tree) in enumerate(zip(pins,trees)):
    root=out/f'v{v}';root.mkdir(parents=True,exist_ok=True)
    for i,n in enumerate(names):
        name=f'family-{i:02d}'
        (root/name).write_bytes(tree[n])
        print(f'{v}\t{pin}\t{name}\t{n.decode()}\t{len(tree[n])}\t{hashlib.sha256(tree[n]).hexdigest()}')
