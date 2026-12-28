import json,struct,fractions
F=fractions.Fraction
cols=json.load(open('studies/3316/expected.json'));result=[]
for c in cols:
 name=c['name'];dim=c['dim'];md=c['maxdef'];mr=c['maxrep'];raw=[bytes.fromhex(v)for v in c['values']];width=len(raw[0]);rows=[];row=-1;ord=0;values=iter(raw);cur=None
 # Decode the independently specified repetition/definition fixture, not native receipts.
 for code in c['levels']:
  rep,df=divmod(code,md+1)
  if rep==0:row+=1;ord=0
  if rep<mr:
   if cur is not None:assert len(cur[2])==dim;rows.append(cur);cur=None
   if df==md:cur=(row,ord,[]);ord+=1
   elif name=='vector_list' and df==1:ord+=1
  if df==md:assert cur is not None;cur[2].append(next(values))
 if cur is not None:assert len(cur[2])==dim;rows.append(cur)
 assert next(values,None) is None
 def decode(b):
  if name in ('vector_float','vector_double','vector_flba'):return F(struct.unpack({'vector_float':'<f','vector_double':'<d','vector_flba':'<e'}[name],b)[0])
  if name=='vector_boolean':return F(b[0])
  if name=='vector_unsigned_long':return F(int.from_bytes(b,'little'))
  d=int.from_bytes(b,'big' if name=='vector_flba_decimal' else 'little',signed=True)
  return F(d,100) if 'decimal' in name else F(d)
 queries=[bytes(width*dim),b''.join(rows[0][2])];out=[]
 for q in queries:
  qq=[decode(q[i:i+width])for i in range(0,len(q),width)];scores=[]
  for r,o,v in rows:
   d=sum((a-decode(b))**2 for a,b in zip(qq,v));scores.append((d,r,o))
  out.append(dict(query=q.hex(),hits=[dict(row=r,ordinal=o,numerator=str(d.numerator),denominator=str(d.denominator))for d,r,o in sorted(scores)]))
 path=[name,'vec'] if name=='vector_nested' else [name,'list','element'] if name=='vector_list' else [name]
 result.append(dict(name=name,path=path,queries=out))
print(json.dumps(result,indent=2))
