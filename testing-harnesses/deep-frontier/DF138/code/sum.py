# sum.py OUTDIR...: end, quiet and mean store bytes, CPU, writes, modeled reads
import json,sys,glob,os
for d in sorted(sum([glob.glob(a) for a in sys.argv[1:]],[])):
    L=[json.loads(l) for l in open(d+'/life.jsonl')]
    q=[x for x in L if x['epoch']=='quiet']; L=[x for x in L if x['epoch']!='quiet']
    if not L: continue
    m=L[-1].get('model') or {}; w=[v[0] for v in m.values()]; dep=[v[6] for v in m.values()]
    f=sum(int(l.split()[0]) for l in open(d+'/files.txt') if 'plan-cache' not in l) if os.path.exists(d+'/files.txt') else 0
    sh=L[-1]['shape']
    print(f"{os.path.basename(d):34} end {L[-1]['auth']/1e3:8.0f} quiet {q[0]['auth']/1e3 if q else 0:8.0f} mean {sum(x['auth'] for x in L)/len(L)/1e3:8.0f} KB | cpu {sum(x['cpu'] for x in L):6.1f} s wr {sum(x['wr'] for x in L)/1e6:7.1f} MB fail {sum(x['failed'] for x in L)} | whole ms sum {sum(w):7.1f} max {max(w or [0]):6.1f} depth max {max(dep or [0]):.0f} | cdc {sh.get('cdc',0)} delta {sh.get('delta',0)} ghosts {sh.get('ghosts',0)}")
