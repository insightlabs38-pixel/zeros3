import re,statistics,collections,pathlib,json
x=(pathlib.Path(__file__).parent/'out/panel.txt').read_text();rows=re.findall(r'paired source=(\d+) query=(\w+) bytes=(\d+) graph=(true|false) rep=(\d+) samples=(\d+) cpu_ns=(\d+) wall_ns=(\d+)',x);g=collections.defaultdict(lambda:collections.defaultdict(list))
for s,q,n,a,r,k,c,w in rows:g[(s,q,n)][a].append((int(c)/int(k)/1e6,int(w)/int(k)/1e6))
out={}
for kind in ['child','whole']:
 keys=[k for k in g if (k[1]=='whole')==(kind=='whole')];d={}
 for arm in ['false','true']:
  d['raw' if arm=='false' else 'graph']={name:statistics.median(statistics.median(v[i] for v in g[k][arm]) for k in keys) for i,name in enumerate(['cpu_ms','wall_ms'])}
 ratio=[tuple(statistics.median(v[i] for v in g[k]['true'])/statistics.median(v[i] for v in g[k]['false']) for i in range(2)) for k in keys]
 d['ratios_min_median_max']={name:[f(v[i] for v in ratio) for f in (min,statistics.median,max)] for i,name in enumerate(['cpu','wall'])};d['distinct_lanes']=len(keys);out[kind]=d
out['groups']=len(rows);out['requests']=sum(int(x[5]) for x in rows);print(json.dumps(out,indent=2))
