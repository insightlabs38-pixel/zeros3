"""Fetch matched Pythia/OLMo tail rows disjoint from the MA4106 sample."""
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import sys

D=Path(__file__).resolve().parent
sys.path.insert(0,str(D.parent/'lr970'))
from acquire import grab
data=D/'data';data.mkdir(exist_ok=True)
def digest(b):return hashlib.sha256(b).hexdigest()
def get(seed,prior):
    w=4 if seed['dtype']=='F32' else 2
    nr,nc=seed['original_shape']; row=w*nc
    tail=int(seed['row_start'])+seed['shape'][0]
    nrows=min((2<<20)//row,nr-tail)
    at=nr-nrows
    assert at>=tail and nrows>0
    first=seed['offset']-seed['row_start']*row
    off=first+at*row; n=row*nrows
    assert n>0 and n<=2<<20 and off+n<=seed['total']
    name=seed['file'].replace('-rows.raw','-tailrows.raw')
    target=data/name
    want=dict(seed,file=name,shape=[nrows,nc],count=n,row_start=at,offset=off)
    del want['sha256']
    old=prior.get(name)
    if old:
        assert all(old[k]==v for k,v in want.items())
        if target.exists() and digest(target.read_bytes())==old['sha256']:return old
    raw,total=grab(seed['source'],seed['revision'],off,n)
    assert len(raw)==n and total==seed['total']
    row2=dict(want,sha256=digest(raw))
    if old:assert old==row2
    target.write_bytes(raw)
    return row2

manifest=D/'manifest.json'
saved=json.loads(manifest.read_text()) if manifest.exists() else []
known={e['file']:e for e in saved}
sources=[r for r in json.loads((D.parent/'ma4106'/'manifest.json').read_text()) if r['family'] in ('pythia','olmo')]
assert len(sources)==18
with ThreadPoolExecutor(max_workers=2) as pool:
    rows=list(pool.map(lambda seed:get(seed,known),sources))
for x in rows:
    assert all((y['row_start'],y['shape'],y['dtype'])==(x['row_start'],x['shape'],x['dtype']) for y in rows if (y['family'],y['role'])==(x['family'],x['role']))
if saved:assert rows==saved
else:manifest.write_text(json.dumps(rows,indent=2)+'\n')
print("Verified",len(rows),"independent tail slices",sum(e['count'] for e in rows),"B")
