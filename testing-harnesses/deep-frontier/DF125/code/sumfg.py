# sumfg.py FILE: foreground latency while maintenance runs, and the same ranges idle, per arm and epoch (ms)
import json,sys,collections,statistics as st
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
    r=json.loads(l)
    if 'fg_n' in r: d[r['arm'],r['epoch']].append(r)
K=['maint_s','maint_cpu','fg_get64k_p50','fg_get64k_p99','fg_put16k_p99','idle_get64k_p50','idle_get64k_p99','idle2_get64k_p50','idle2_get64k_p99']
print('arm    ep  '+'  '.join('%-22s'%k for k in K))
for (a,e),rs in sorted(d.items(),key=lambda x:(x[0][1],x[0][0])):
    print('%-6s %d   '%(a,e)+'  '.join('%-22s'%('/'.join('%.4g'%(r[k]*(1)) for r in rs)) for k in K))
