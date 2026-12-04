import json,sys
for l in sys.stdin:
    if not l.startswith('{'):
        i=l.find('{')
        if i<0: continue
        l=l[i:]
    r=json.loads(l)
    for st in ('current','planned','oracle'):
        p=r.get(st)
        if isinstance(p,dict): print(r['step'], st, {k:p.get(k) for k in ('bytes','pins','deltas','cdc','write_bytes','objective')})
    print(r['step'], 'alloc', r.get('alloc'), 'packs', (r.get('by_dir') or {}).get('packs'), r.get('kinds'), 'cpu', r.get('cpu_s'))
