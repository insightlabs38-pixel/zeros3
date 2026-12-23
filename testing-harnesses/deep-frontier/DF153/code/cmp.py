#!/usr/bin/env python3
"""cmp.py TAG BASE NEW...: per lifecycle, CPU of the epochs and whether every epoch's plan, forms and sizes agree"""
import json,sys,glob,os
S=os.environ.get('S','/tmp/claude-0/-home-user-zeros3/1a3db0bc-efef-598a-9093-577f00041b51/scratchpad')
tag,base,*new=sys.argv[1:]
load=lambda f:[json.loads(l) for l in open(f)]
key=lambda r:[(x.get('forms'),x.get('shape'),x.get('changes'),x.get('failed')) for x in r]
import math; tot={}
for f in sorted(glob.glob(f'{S}/out/{tag}/{base}-*/life.jsonl')):
    n=f.split('/')[-2][len(base)+1:]; b=load(f); row=[f'{n:26}', f"{sum(x['cpu'] for x in b):7.2f}"]
    for a in new:
        g=f'{S}/out/{tag}/{a}-{n}/life.jsonl'
        if not os.path.exists(g): row.append('   -'); continue
        r=load(g); c=sum(x['cpu'] for x in r); q=c/sum(x['cpu'] for x in b); tot.setdefault(a,[]).append(q)
        row.append(f"{a} {c:7.2f} x{q:.2f} plans {'same' if key(r)==key(b) else 'DIFFER'} size {r[-1]['auth']/b[-1]['auth']:.4f}")
    print(' '.join(row))
for a,v in tot.items(): print(a,'geomean x%.3f'%math.exp(sum(map(math.log,v))/len(v)))
