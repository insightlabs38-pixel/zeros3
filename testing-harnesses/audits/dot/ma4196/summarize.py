"""Summarize native application-source counters; no elapsed/device inference."""
from pathlib import Path
import re, sys

def load(path):
    rows, spaces = {}, {}
    exact=0
    for s in Path(path).read_text().splitlines():
        if 'MA4196 exact:' in s:
            exact+=1
        if 'MA4196 ' not in s:
            continue
        marker,payload=s.split('MA4196 ',1)
        x=dict(re.findall(r'(\w+)=([\w-]+)',payload))
        if payload.startswith('load '):
            k=x['family'], x['warm'], x['mode'], int(x['index']), int(x['width'])
            assert k not in rows
            rows[k]={a:int(b) for a,b in x.items() if re.fullmatch(r'-?\d+',b)}|{'zn7':x['zn7']}
        if payload.startswith('family='):
            spaces[x['family'],x['warm'],x['mode']]=int(x['alloc'])
    assert len(rows)==192 and len(spaces)==16 and exact==4, (len(rows),len(spaces),exact)
    return rows,spaces

def inspect(focus,race):
    rows,spaces=load(focus)
    other,alt=load(race)
    assert rows==other, next((k, rows[k],other.get(k)) for k in rows if rows[k]!=other.get(k))
    assert spaces==alt
    n=0
    for k, row in rows.items():
        if k[1]=='false' and k[4] in (4096, 131072, 524288) and row['zn7']=='true':
            assert row['shadow_logical']==row['container_payload'], (k,row)
            n+=1
    assert n==18
    print(f'Exact application counters: {len(rows)} native scope rows ordinary/race; cold top payload agreement={n}/18 scoped batches')
    for f in ('pythia','olmo'):
        for w in ('false','true'):
            for m in ('cdc','stock','window32','window16'):
                scope=rows[f,w,m,1,4096]
                print(f,w,m,spaces[f,w,m],*(scope[x] for x in ('packed','calls','container_payload','shadow_logical','uniform_logical')))

if __name__=='__main__':
    inspect(*sys.argv[1:])
