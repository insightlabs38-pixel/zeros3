import collections,sys,json
for d in sys.argv[1:]:
  c=collections.Counter(); z=collections.Counter(); n=collections.Counter()
  for l in open(d+'/files.txt'):
    a,b,p=l.split(' ',2); p=p.strip()
    k='DIR' if p.endswith('/') else p.split('/')[0]; c[k]+=int(a); z[k]+=int(b); n[k]+=1
  print(d.split('/')[-1],[(k,v//1000,z[k]//1000,n[k]) for k,v in c.most_common()])
  rs=[json.loads(l) for l in open(d+'/index.jsonl')]
  nm={r['sha']:r['key'][-2:] or 'GHOST' for r in rs}
  print('  ',' '.join(f"{r['key'][-2:] or 'GH'}:{'J' if r.get('joint') else r['form']}{r.get('depth','')}<{','.join(nm.get(b,'?') for b in r.get('bases') or [])}={r['phys']}" for r in sorted(rs,key=lambda r:r['key'])))
