import json,re,statistics,sys
d={}
for l in open(sys.argv[1]):
    if 'MA3182_LANE' not in l:continue
    r={k:int(v) for k,v in re.findall(r'(\w+)=(\d+)',l)}
    i=(r['readers'],r['round'],r['arm'])
    assert i not in d
    d[i]=r
assert len(d)==24
out={}
for count in (1,2):
    out[str(count)]={}
    for arm in range(4):
        cell={}
        for name in ('reads','stored','allocated','cpu','ns','high','overlap'):
            values=[d[count,r,arm][name] for r in range(3)]
            ratios=[v/d[count,r,0][name] for r,v in enumerate(values)]
            cell[name]=dict(median=statistics.median(values),ratio=statistics.median(ratios),values=values)
        out[str(count)][str(arm)]=cell
print(json.dumps(out,indent=2))
