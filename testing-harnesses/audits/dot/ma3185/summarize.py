import json,re,statistics,sys
rows={}
for l in open(sys.argv[1]):
    m=re.search(r'/r(\d+)-(stock|hash|prealloc|both)\.log:',l)
    assert m
    key=(int(m[1]),m[2])
    assert key not in rows
    rows[key]={k:int(v) for k,v in re.findall(r'(\w+)=(\d+)',l)}
assert len(rows)==16
out={}
for a,b in [('hash','stock'),('both','prealloc'),('both','stock'),('prealloc','stock'),('both','hash')]:
    cell={}
    for f in ('open_alloc','open_cpu','open_ns','live'):
        v=[rows[i,a][f]/rows[i,b][f] for i in range(4)]
        cell[f]=dict(median=statistics.median(v),ratios=v)
    out[f'{a}/{b}']=cell
print(json.dumps(out,indent=2))
