import pathlib,sys,json,hashlib,math,collections,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('rows=[]\nfor q in')])
s=pathlib.Path('studies/4411/reference.py').read_text();exec(s[s.index('def canonical('):s.index('rows=[]\nfor q in')])
rows=[]
for q in json.load(open('studies/4412/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];x,old=decode(b,q['width'],q['block'],q['rsi'],q['count']);assert sha(np.asarray(x[:q['count']],dtype='>u4').tobytes())==q['codeSHA'];assert encode(x,old,q['width'],q['block'],q['rsi'])==b
 again,new=canonical(x[:q['count']],q['width'],q['block'],q['rsi']);tail=x[q['count']:];assert all(v==x[q['count']-1] for v in tail)
 rows.append(dict(file=q['file'],canonicalExact=again==b,modesExact=old==new,tail=len(tail),modes=dict(collections.Counter(f'{r[0]}/{r[1]}' for r in old))));print(q['file'],again==b,file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'exact':sum(r['canonicalExact'] for r in rows),'fields':len(rows)},separators=(',',':')))
