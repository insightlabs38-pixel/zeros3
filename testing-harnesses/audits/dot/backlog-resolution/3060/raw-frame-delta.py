import pathlib,sys,json,struct,hashlib,collections
# Only the actual frame splitter, independent of its prior size model.
src=pathlib.Path('studies/3056/metadata-history-frames.py').read_text();exec(src.split('allframes=[]')[0]);root=pathlib.Path(sys.argv[1]);oracle=json.load(open('studies/3055/out/result.json'))
def uv(n):return max(1,(n.bit_length()+6)//7)
def recipe(src,dst,seed=16):
 index=collections.defaultdict(list)
 for i in range(len(src)-seed+1):
  key=src[i:i+seed];v=index[key]
  if len(v)<4:v.append(i)
 out=[];start=0;i=0
 while i+seed<=len(dst):
  best=0;at=0
  for k in index.get(dst[i:i+seed],()):
   n=seed
   while i+n<len(dst) and k+n<len(src) and dst[i+n]==src[k+n]:n+=1
   if n>best:best=n;at=k
  if best>=seed:
   if i>start:out.append(('add',dst[start:i]))
   out.append(('copy',at,best));i+=best;start=i
  else:i+=1
 if start<len(dst):out.append(('add',dst[start:]))
 rebuilt=b''.join(v[1] if v[0]=='add' else src[v[1]:v[1]+v[2]] for v in out);assert rebuilt==dst
 # One base digest and exact recipe vector count. Tag + varints + literal bytes.
 cost=32+uv(len(out))+sum(1+uv(len(x[1]))+len(x[1]) if x[0]=='add' else 1+uv(x[1])+uv(x[2]) for x in out)
 return cost,len(out),sum(x[2] for x in out if x[0]=='copy')
frames=[];seen=set();out=[];newtotal=delta_total=0
for i,r in enumerate(oracle):
 b=(root/'__meta'/r['file']).read_bytes();f,parts,body=parse(b);rows=[]
 for j,d in enumerate(f):
  ident=sha(d)
  if ident in seen:rows.append(dict(frame=j,bytes=len(d),choice='identical',delta_bytes=0));continue
  seen.add(ident);newtotal+=len(d);candidates=[]
  for age in (1,2):
   if i<age:continue
   prev=frames[i-age]
   if j>=len(prev):continue
   cost,ops,copied=recipe(prev[j],d);candidates.append((cost,age,ops,copied))
  if candidates:
   c=min(candidates);choice='delta' if c[0]<len(d) else 'literal';delta_total+=min(c[0],len(d));rows.append(dict(frame=j,bytes=len(d),choice=choice,delta_bytes=min(c[0],len(d)),best_cost=c[0],base_age=c[1],ops=c[2],copied_bytes=c[3]))
  else:delta_total+=len(d);rows.append(dict(frame=j,bytes=len(d),choice='literal',delta_bytes=len(d)))
 frames.append(f);out.append(dict(timestamp=r['timestamp'],rows=rows))
print(json.dumps(dict(unique_frame_bytes=newtotal,modeled_delta_bytes=delta_total,rows=out),indent=2))
