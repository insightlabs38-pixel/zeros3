import gzip,json,pathlib,random,statistics,hashlib,re
out=pathlib.Path(__file__).parent/'out';base=out.parent.parent
raw=gzip.decompress((base/'5345/out/native-graphs.json.gz').read_bytes());graphs=json.loads(raw)
# Go generated size classes, pinned toolchain's allocator table.
p=pathlib.Path('/tmp/zs-go1275/go/src/internal/runtime/gc/sizeclasses.go')
if not p.exists():p=pathlib.Path('/tmp/zs-go1275/go/src/runtime/sizeclasses.go')
data=p.read_text();m=re.search(r'(?:class_to_size|SizeClassToSize)[^=]*=\s*\[[^\]]*\][^{]*\{([^}]+)\}',data,re.S)
if m is None:raise RuntimeError('size class source')
sizes=[int(x)for x in re.findall(r'\d+',m.group(1))];assert sizes[0]==0 and len(sizes)>40
def charge(n):return next((s for s in sizes if s>=n),(n+8191)//8192*8192)
def groups(deg,target):
 if target==0:return [(i,i+1,charge(4*d))for i,d in enumerate(deg)if d]
 out=[];start=0;used=0
 for i,d in enumerate(deg):
  if used and used+d>target:
   out.append((start,i,charge(4*max(target,used))));start=i;used=0
  used+=d
  if d>target:out.append((start,i+1,charge(4*used)));start=i+1;used=0
 if used:out.append((start,len(deg),charge(4*used)))
 return out
res=[]
for g in graphs:
 e={int(k):len(v)for k,v in g['Edges'].items()};ids=sorted(e);degree=[e[i]for i in ids];n=len(degree)
 for target in [0,64,128,256,512,1024]:
  pages=[degree[i:i+64]for i in range(0,n,64)]
  slabs=[(i*64+a,i*64+b,c)for i,p in enumerate(pages)for a,b,c in groups(p,target)];initial=sum(c for a,b,c in slabs)
  for fraction in [0,.01,.1,.5,.9,.99]:
   for policy in ('sequential','scattered'):
    r=random.Random(5373+int(fraction*100));changed=set(range(int(n*fraction)))if policy=='sequential'else set(r.sample(range(n),int(n*fraction)))
    retained=sum(c for a,b,c in slabs if any(i not in changed and degree[i]>0 for i in range(a,b)))
    new=sum(charge(4*degree[i])for i in changed)
    res.append(dict(graph=g['Name'],rows=n,degree_sum=sum(degree),target=target,initial=initial,initial_allocs=len(slabs),fraction=fraction,selection=policy,old_retained=retained,new_rows=new,post=retained+new))
(out/'slabs.json').write_text(json.dumps(dict(source_sha=hashlib.sha256(raw).hexdigest(),classes_sha=hashlib.sha256(data.encode()).hexdigest(),arms=res),indent=2)+'\n')
for g in graphs:
 q=[x for x in res if x['graph']==g['Name']and x['fraction']==.9 and x['selection']=='scattered'];b=q[0]
 print(g['Name'],[(x['target'],round(x['initial']/b['initial'],3),round(x['initial_allocs']/b['initial_allocs'],3),round(x['post']/b['post'],3))for x in q])
