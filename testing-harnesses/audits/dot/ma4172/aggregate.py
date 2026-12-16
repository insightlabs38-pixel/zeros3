"""Compare native ZN7 geometry at matched immutable version and request width."""
import json
from pathlib import Path
import re
import sys

def receipts(path):
    counts={}
    roots={}
    layouts={}
    for line in Path(path).read_text().splitlines():
        m=re.search(r'MA4172 (load|family=|container )(.*)',line)
        if not m:
            continue
        t,data=m.groups()
        if t=='family=':data='family='+data
        d=dict(x.split('=',1) for x in data.split())
        k=(d['family'],d['mode'])
        pick=counts if t=='load' else roots if t=='container ' else layouts
        if t in ('load','container '):k+=(int(d['index']),)
        if t=='load':k+=(int(d['width']),)
        assert k not in pick,k
        if t=='load':
            assert d['warm']=='false' and int(d['cache_hits'])==0 and int(d['packed'])+int(d['loose'])>0
            assert sum(int(d[q]) for q in ('container_payload','other_payload'))<=int(d['packed'])
        pick[k]=d
    assert len(counts)==180,len(counts)
    assert len(layouts)==15,len(layouts)
    return counts,roots,layouts

a,ra,la=receipts(sys.argv[1])
b,rb,lb=receipts(sys.argv[2])
assert a==b,'ordinary/race packed or attribution mismatch'
assert ra==rb,'ordinary/race encoded container mismatch'
for k in la:
    assert {x:y for x,y in la[k].items() if x!='logical'}=={x:y for x,y in lb[k].items() if x!='logical'},k
families={}
for family in sorted(set(k[0] for k in a)):
    cases={}
    for mode in ('stock','piece8','piece16','window16','both'):
        stats={'allocated':int(la[family,mode]['alloc']),'forms':{}}
        for index in range(3):
            xs={}
            for k,d in sorted(a.items()):
                if k[:3]==(family,mode,index):
                    w=k[-1]
                    xs[w]={x:int(d[x]) for x in ('packed','calls','container_payload','container_records','other_payload')}
            stats['forms'][index]={'contains_zn7':(family,mode,index) in ra,'sizes':xs}
            if (family,mode,index) in ra:
                d=ra[family,mode,index]
                stats['forms'][index]['container']={x:d[x] for x in ('sha','pieces','encoded')}
        cases[mode]=stats
    families[family]=cases
print(json.dumps(families,indent=2))
