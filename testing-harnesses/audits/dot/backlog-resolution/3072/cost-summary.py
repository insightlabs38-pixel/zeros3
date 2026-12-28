import pathlib,re,statistics,collections,json
x=(pathlib.Path(__file__).parent/'out/panel.txt').read_text();rows=re.findall(r'paired source=(\d+) frame=(-?\d+) declared=(true|false) bytes=(\d+) samples=(\d+) cpu_ns=(\d+) wall_ns=(\d+)',x);g=collections.defaultdict(lambda:collections.defaultdict(list))
for s,q,a,n,k,c,w in rows:g[(s,q,n)][a].append((int(c)/int(k)/1e6,int(w)/int(k)/1e6))
out={}
for kind in ['selected','whole']:
 keys=[k for k in g if (k[1]=='-1')==(kind=='whole')];d={}
 for arm in ['false','true']:d['raw' if arm=='false' else 'aligned']={n:statistics.median(statistics.median(v[i] for v in g[k][arm]) for k in keys) for i,n in enumerate(['cpu_ms','wall_ms'])}
 d['lanes']=len(keys);out[kind]=d
out['groups']=len(rows);out['requests']=sum(int(x[4]) for x in rows);out['pack']=[5812224,3313664];out['store']=[5840896,3395584];print(json.dumps(out,indent=2))
