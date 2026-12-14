import json,re,statistics,sys
rows={}
for line in open(sys.argv[1]):
    m=re.search(r'/r(\d+)-(stock|compact|reference)\.log:',line)
    assert m
    key=(int(m[1]),m[2]);assert key not in rows
    rows[key]={k:int(v) for k,v in re.findall(r'\b(live|released|signed_alloc|open_alloc|ns|cpu|gc|pause_ns)=(\d+)\b',line)}
assert len(rows)==18
ans={}
for key in ('ns','cpu','live','released','signed_alloc','open_alloc'):
    out={}
    for a,b in (('compact','stock'),('compact','reference'),('reference','stock')):
        p=[rows[(r,a)][key]/rows[(r,b)][key] for r in range(6)]
        out[f'{a}/{b}']=dict(median=statistics.median(p),lower_pairs=sum(x<1 for x in p),all=p)
    ans[key]=out
ans["gc"]={f"{r}:{a}":rows[(r,a)]['gc'] for r,a in rows}
ans["pause_ns"]={f"{r}:{a}":rows[(r,a)]['pause_ns'] for r,a in rows}
print(json.dumps(ans,indent=2))
