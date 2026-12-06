import collections, gzip, sys

def varint(b,i):
 x=0
 for n in range(0,70,7):
  v=b[i];i+=1;x|=(v&127)<<n
  if v<128:return x,i
 raise ValueError
def fields(b):
 i=0
 while i<len(b):
  tag,i=varint(b,i);f,w=tag>>3,tag&7
  if w==0:v,i=varint(b,i)
  elif w==2:
   n,i=varint(b,i);v=b[i:i+n];i+=n
  elif w in [1,5]:n=8 if w==1 else 4;v=b[i:i+n];i+=n
  else:raise ValueError(w)
  yield f,v
def arr(b,n):
 x=[]
 for f,v in fields(b):
  if f!=n:continue
  if isinstance(v,int):x.append(v)
  else:
   i=0
   while i<len(v):a,i=varint(v,i);x.append(a)
 return x
s=collections.defaultdict(list)
for k,v in fields(gzip.open(sys.argv[1],'rb').read()):s[k].append(v)
names=[x.decode() for x in s[6]]
functions={f.get(1):names[f[2]] for v in s[5] if 2 in (f:=dict(fields(v)))}
locations={}
for b in s[4]:
 f=dict(fields(b))
 locline=[dict(fields(v)) for k,v in fields(b) if k==4]
 locations[f.get(1)]=[functions.get(l.get(1),'?') for l in locline]
tops=[collections.Counter() for v in s[1]]
for b in s[2]:
 ids=arr(b,1);vals=arr(b,2)
 top=locations.get(ids[0],[]) if ids else []
 name=top[0] if top else '?'
 for d,v in zip(tops,vals):d[name]+=v
for ty,c in zip(s[1],tops):
 f=dict(fields(ty));print(names[f.get(1,0)],sum(c.values()))
 for n,v in c.most_common(15):print(v,n)
