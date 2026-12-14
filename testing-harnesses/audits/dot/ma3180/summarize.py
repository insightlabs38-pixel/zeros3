import json
import re
import statistics
import sys
rows={}
for l in open(sys.argv[1]):
    if "MA3180_LANE" not in l:
        continue
    v={k:int(x) for k,x in re.findall(r'(\w+)=(\d+)',l)}
    key=v['round'],v['arm']
    assert key not in rows
    if 'stored' not in v:v['stored']=v['wire']  # early labels meant local stored payload
    rows[key]=v
assert len(rows)==20
out={}
for i in (1,2,3):
    out[str(i)]={}
    for f in ('reads','stored','high','allocated','cpu','ns'):
        ratios=[rows[r,i][f]/rows[r,0][f] for r in range(5)]
        out[str(i)][f]={'median_ratio':statistics.median(ratios),'lower_pairs':sum(x<1 for x in ratios),'ratios':ratios}
out['vs_same_stock']={}
for i in (1,2):
    out['vs_same_stock'][str(i)]={}
    for f in ('reads','stored','high','allocated','cpu','ns'):
        ratios=[rows[r,i][f]/rows[r,3][f] for r in range(5)]
        out['vs_same_stock'][str(i)][f]={'median_ratio':statistics.median(ratios),'lower_pairs':sum(x<1 for x in ratios),'ratios':ratios}
print(json.dumps(out,indent=2))
