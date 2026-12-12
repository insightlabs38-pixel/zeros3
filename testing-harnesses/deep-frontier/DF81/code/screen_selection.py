import json,sys,collections
rows=[json.loads(l) for l in open(sys.argv[1])]
ratios=[];sel_kind=collections.Counter();opt_bins=collections.Counter();tot=0
selrank=collections.Counter()
for r in rows:
    opts=r['opts']
    deltas=[o for o in opts if 'delta' in o['l']]
    if not deltas: continue
    mn=min(o['bytes'] for o in deltas)
    sel=[o for o in opts if o['sel']][0]
    sel_kind[(sel['l'], sel['u'], len(sel['b'] or []))]+=1
    if sel in deltas:
        ratios.append(sel['bytes']/mn)
        rank=sorted(o['bytes'] for o in deltas).index(sel['bytes'])
        selrank[min(rank,9)]+=1
    for o in deltas:
        tot+=1
        q=o['bytes']/mn
        b='<=1.05' if q<=1.05 else '<=1.25' if q<=1.25 else '<=2' if q<=2 else '>2'
        opt_bins[b]+=1
print('nodes',len(rows),'delta opts',tot, dict(opt_bins))
print('selected kinds',sel_kind.most_common())
ratios.sort()
print('selected bytes / min delta bytes: max %.3f p90 %.3f p50 %.3f'%(ratios[-1],ratios[int(.9*len(ratios))],ratios[len(ratios)//2]), 'rank',sorted(selrank.items()))
