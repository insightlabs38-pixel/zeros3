from collections import OrderedDict
import json,re,sys
arms={}
for line in open(sys.argv[1]):
    if 'MA3176_TRACE' not in line:continue
    f=dict(re.findall(r'(\w+)=([a-f\d-]+)',line.split('MA3176_TRACE')[1]))
    arm=int(f['arm']);rows=arms.setdefault(arm,[])
    assert int(f['n'])==len(rows)
    rows.append((f['sha'],int(f['logical']),int(f['stored'])))
assert len(arms)==2
d={}
for arm,rows in arms.items():
    out={}
    for mib in (8,12,16,24):
        cache=OrderedDict();total=hits=use=0;cap=mib<<20
        for key,logical,stored in rows:
            if key in cache:
                n=cache[key]
                assert n==logical
                cache.move_to_end(key)
                hits+=1;use+=stored
                continue
            if logical>cap:continue
            while total+logical>cap:
                _,n=cache.popitem(last=False)
                total-=n
            cache[key]=logical;total+=logical
        out[str(mib)]=dict(model_hits=hits,model_saved_stored=use)
    d[str(arm)]=dict(count=len(rows),reuse=out)
print(json.dumps(d,indent=2))
