# tab.py RAW SET...: one line per family from s3panel rows; means of the two runs, spread of CPU
import json,sys,collections
def rows(p):
    d=collections.defaultdict(list); ok=True
    for l in open(p):
        r=json.loads(l); ok=ok and r.get('ok',True)
        if not r.get('phase'): d[r['arm'].split('-')[0]].append(r)
    return d,ok
F=[('alloc',lambda r:r['quiet']['alloc']['total']/1e6),('packs',lambda r:r['quiet']['alloc'].get('packs',0)/1e6),('maint',lambda r:r['maint_cpu']+r['quiet']['cpu']),('hwm',lambda r:max(r['hwm'],r['reads']['hwm'])/2**20),
('wcpu',lambda r:r['reads']['first_whole_cpu']),('wp50',lambda r:r['reads']['first_p50_ms']),('4kp50',lambda r:r['reads']['r4k_p50_ms']),('4kp95',lambda r:r['reads']['r4k_p95_ms']),('4kcpu',lambda r:r['reads']['r4k_cpu']),('1mp50',lambda r:r['reads']['r1m_p50_ms']),('1mp95',lambda r:r['reads']['r1m_p95_ms'])]
print('| set | logical MB | '+' | '.join(n for n,_ in F)+' | exact, verify |')
for s in sys.argv[2:]:
    d,ok=rows(f'{sys.argv[1]}/{s}.jsonl'); L=d['pin'][0]['logical']/1e6
    c=[]
    for n,f in F:
        a=[f(r) for r in d['pin']]; b=[f(r) for r in d['new']]; m=lambda v:sum(v)/len(v)
        g=lambda x: ('%.2f'%x if x<100 else '%.0f'%x)
        t=f'{g(m(a))} to {g(m(b))}'
        if n=='maint': t+=f' ({min(a):.1f}-{max(a):.1f}, {min(b):.1f}-{max(b):.1f})'
        c.append(t+f' ({m(b)/m(a):.2f})' if m(a) else t)
    print(f'| {s} | {L:.1f} | '+' | '.join(c)+f' | {ok} |')
