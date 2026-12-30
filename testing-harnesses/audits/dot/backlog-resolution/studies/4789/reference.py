import pathlib,sys,json,struct,duckdb,random,bisect
sha=lambda b:__import__('hashlib').sha256(b).hexdigest();root=pathlib.Path(sys.argv[1]);sparse=pathlib.Path(sys.argv[2]);dup=pathlib.Path(sys.argv[3]);out=[];rng=random.Random(4789)
inputs=[(a,root,'fact','id') for a in json.load(open('studies/4717/out/source.json'))['rows']]+[(a,sparse,'t','k') for a in json.load(open('studies/4773/out/source.json'))]+[(a,dup,'t','k') for a in json.load(open('studies/4786/out/source.json'))]
for i,(a,loc,t,k) in enumerate(inputs):
 z=(loc/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];c=duckdb.connect(str(loc/a['file']),read_only=True);rows=c.execute(f'select {k},rowid from {t} order by {k},rowid').fetchall();keys=sorted(set(x[0] for x in rows));qs=[(-10,10,True,True),(-10,10,False,False),(keys[0],keys[0],True,True),(keys[-1],keys[-1],True,True),(keys[0],keys[0],False,True),(None,keys[0],True,True),(keys[-1],None,True,True),(None,None,True,True)]
 for j in range(12):
  a0=rng.randrange(len(keys));a1=min(len(keys)-1,a0+rng.randrange(0,min(10,len(keys))));qs.append((keys[a0],keys[a1],bool(j&1),bool(j&2)))
 selected=[]
 for lo,hi,li,ui in qs:
  pred=[];args=[]
  if lo is not None:pred.append(f'{k} '+('>=' if li else '>')+' ?');args.append(lo)
  if hi is not None:pred.append(f'{k} '+('<=' if ui else '<')+' ?');args.append(hi)
  rr=c.execute(f'select {k},rowid from {t}'+(' where '+' and '.join(pred) if pred else '')+f' order by {k},rowid',args).fetchall();selected.append(dict(hasLower=lo is not None,hasUpper=hi is not None,lower=lo or 0,upper=hi or 0,lowerInclusive=li,upperInclusive=ui,count=len(rr),sha=sha(b''.join(struct.pack('<qQ',k,v) for k,v in rr))))
 c.close();out.append(dict(profile=a['profile'],file=a['file'],lane='fact' if i<6 else 'sparse' if i<8 else 'duplicate',table=t,sourceSHA=a['sourceSHA'],fullCount=len(rows),ranges=selected))
print(json.dumps(out,separators=(',',':')))
