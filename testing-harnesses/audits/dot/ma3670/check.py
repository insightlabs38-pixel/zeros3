from pathlib import Path
import json
import re
import sys

data=Path(sys.argv[1]).read_text()
want={'protected','dense','wide-cold','wide-warm'}
by={}
for line in data.splitlines():
    if 'MA3670 exact ' not in line:
        continue
    d=dict(re.findall(r'(\w+)=([^\s]+)',line))
    shape,round_,mode=d['shape'],int(d['r']),int(d['mode'])
    k=(round_,mode)
    assert shape in want and re.fullmatch('[0-9a-f]{64}',d['digest'])
    assert k not in by.setdefault(shape,{})
    by[shape][k]=d
assert set(by)==want
out={}
for shape,rows in by.items():
    assert set(rows)=={(r,m) for r in range(3) for m in range(3)}
    assert len({x['digest'] for x in rows.values()})==1
    assert len({x['selected'] for x in rows.values()})==1
    assert len({x['frames'] for x in rows.values()})==1
    out[shape]={'exact_pairs':len(rows),'digest':rows[(0,0)]['digest'],'selected':int(rows[(0,0)]['selected']),'frames':int(rows[(0,0)]['frames'])}
print(json.dumps(out,indent=2,sort_keys=True))
