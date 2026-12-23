#!/usr/bin/env python3
"""sum.py TAG_PREFIX: medians over the rounds PREFIX1.. of the epochs' CPU and the peak RSS, new and A/A against the pin; plans compared in every epoch"""
import json,sys,glob,os,math
from statistics import median
S=os.environ.get('S','.'); pre=sys.argv[1]
rounds=sorted(glob.glob(f'{S}/out/{pre}[0-9]')); names=sorted(os.path.basename(d)[5:] for d in glob.glob(rounds[0]+'/base-*'))
load=lambda f:[json.loads(l) for l in open(f)]
key=lambda r:[(x.get('forms'),x.get('shape'),x.get('changes'),x.get('failed')) for x in r]
g={'new':[],'aa':[]}; same=n=0
print('| held-out family | CPU s: pin | new | A/A | peak RSS MB: pin | new | A/A |\n|---|---|---|---|---|---|---|')
for m in names:
    c,r,ref={}, {}, None
    for d in rounds:
        for a in ('base','new','aa'):
            x=load(f'{d}/{a}-{m}/life.jsonl'); assert 'PASS' in open(f'{d}/{a}-{m}/log').read(),(d,a,m)
            c.setdefault(a,[]).append(sum(e['cpu'] for e in x)); r.setdefault(a,[]).append(int(open(f'{d}/{a}-{m}/rss').read())/1000)
            k=key(x); ref=ref or k; n+=1; same+=k==ref
    q={a:median(c[a])/median(c['base']) for a in c}; z={a:median(r[a]) for a in r}
    for a in g: g[a].append(q[a])
    s=[y/x for x,y in zip(c['base'],c['new'])]
    print(f"| {m} | {median(c['base']):.1f} | **{q['new']:.2f}** ({min(s):.2f}-{max(s):.2f}) | {q['aa']:.2f} | {z['base']:.0f} | {z['new']:.0f} | {z['aa']:.0f} |")
print({a:round(math.exp(sum(map(math.log,v))/len(v)),3) for a,v in g.items()},f'plans equal in {same} of {n} life cycles')
