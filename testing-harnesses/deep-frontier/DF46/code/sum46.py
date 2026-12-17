import json,sys
def alloc(c): return sum(v['alloc'] for v in c.values())
for f in sys.argv[1:]:
  for l in open(f):
    r=json.loads(l)
    out=[f.split('/')[-1], r['family'], 'cold cpu %.2f alloc %d'%(r['cold_cpu_s'], alloc(r['after_cold']['classes']))]
    for k in ('life1','life2'):
      if k in r:
        x=r[k]; out.append('%s del %d cpu %.2f alloc %d rw %d tr %d kept %d'%(k,x['deleted'],x['cpu_s'],alloc(x['classes']),x['packs_rewritten'],x['records_transported'],x['dicts_kept']))
    if 'rebalance_again' in r: out.append('rb %.2f rw %d'%(r['rebalance_again']['cpu_s'], r['rebalance_again']['packs_rewritten']))
    print(' | '.join(out))
