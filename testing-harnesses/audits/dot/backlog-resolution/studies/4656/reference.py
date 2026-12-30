"""Pure in-memory typed semantics for original full + incremental send stream.
No host paths, devices or sockets are created. Huge holes stay unmaterialized.
"""
import pathlib,sys,json,hashlib,struct,copy
z=pathlib.Path(sys.argv[1]).read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4655/out/result.json'));assert sha(z)==m['sourceSHA']
def attrs(c):
 out={}
 for a in c['attrs']:
  v=z[a['offset']:a['offset']+a['bytes']];assert sha(v)==a['sha'];out[a['type']]=v
 return out
def num(b):return struct.unpack('<Q',b)[0]
def ident(a,u,t):return a[u].hex(),num(a[t])
def path(b):
 p=b.decode();assert p=='' or all(x not in ('','.','..') for x in p.split('/'));return p
def node(ino,kind,mode,rdev=0,target=b''):return dict(ino=ino,kind=kind,mode=mode,uid=0,gid=0,rdev=rdev,target=target,size=0,segments=[],mtime=[0,0],xattrs={})
def newdir():return ({'':256},{256:node(256,'dir',0o40755)})
def read(n,off,count):
 assert off>=0 and count>=0 and off+count<=n['size'] and count<=1<<20
 b=bytearray(count)
 for a,data in n['segments']:
  lo=max(off,a);hi=min(off+count,a+len(data))
  if lo<hi:b[lo-off:hi-off]=data[lo-a:hi-a]
 return bytes(b)
def write(n,off,data):
 end=off+len(data);new=[]
 for a,b in n['segments']:
  if a+len(b)<=off or a>=end:new.append((a,b));continue
  if a<off:new.append((a,b[:off-a]))
  if a+len(b)>end:new.append((end,b[end-a:]))
 if data:new.append((off,data))
 n['segments']=sorted(new);n['size']=max(n['size'],end)
def trunc(n,size):
 n['segments']=[(a,b[:size-a]) for a,b in n['segments'] if a<size];n['size']=size
def parentcheck(paths,nodes,p):
 if p=='':return
 parent=p.rpartition('/')[0];assert parent in paths and nodes[paths[parent]]['kind']=='dir'
roots={};receipts=[]
for stream in m['streams']:
 first=stream['commands'][0];a=attrs(first);root=ident(a,1,2)
 if first['type']==1:paths,nodes=newdir();parent=None
 else:parent=ident(a,20,21);assert parent in roots;paths,nodes=copy.deepcopy(roots[parent])
 cloneRefs=[]
 for c in stream['commands'][1:]:
  a=attrs(c);t=c['type'];p=path(a.get(15,b''))
  if t in (3,4,5,6,7,8):
   assert p not in paths;parentcheck(paths,nodes,p);ino=num(a[3]);assert ino not in nodes
   kind={3:'file',4:'dir',5:'special',6:'fifo',7:'socket',8:'symlink'}[t];mode={3:0o100644,4:0o40755,8:0o120777}.get(t,num(a[5]) if 5 in a else 0);n=node(ino,kind,mode,num(a[8]) if 8 in a else 0,a.get(17,b''));paths[p]=ino;nodes[ino]=n
  elif t==9:
   dest=path(a[16]);assert p in paths and dest not in paths;parentcheck(paths,nodes,dest)
   for k in sorted([k for k in paths if k==p or k.startswith(p+'/')],key=len):
    paths[dest+k[len(p):]]=paths.pop(k)
  elif t==10:
   target=path(a[17]);assert p not in paths and target in paths;parentcheck(paths,nodes,p);paths[p]=paths[target]
  elif t in (11,12):
   assert p in paths;ino=paths.pop(p);n=nodes[ino];assert t!=12 or n['kind']=='dir' and not any(k.startswith(p+'/') for k in paths)
   if ino not in paths.values():del nodes[ino]
  elif t==15:
   n=nodes[paths[p]];assert n['kind']=='file';write(n,num(a[18]),a[19])
  elif t==16:
   source=ident(a,20,21);sp=path(a[22]);srcpaths,srcnodes=(paths,nodes) if source==root else roots[source];n=nodes[paths[p]];length=num(a[24]);data=read(srcnodes[srcpaths[sp]],num(a[23]),length);write(n,num(a[18]),data);cloneRefs.append(dict(source=source,path=sp,target=p,bytes=length,sha=sha(data)))
  elif t==17:trunc(nodes[paths[p]],num(a[4]))
  elif t==13:nodes[paths[p]]['xattrs'][a[13]]=a[14]
  elif t==14:del nodes[paths[p]]['xattrs'][a[13]]
  elif t==18:
   n=nodes[paths[p]];n['mode']=(n['mode']&0xf000)|(num(a[5])&0xfff)
  elif t==19:
   n=nodes[paths[p]];n['uid'],n['gid']=num(a[6]),num(a[7])
  elif t==20:nodes[paths[p]]['mtime']=list(struct.unpack('<qI',a[10]))
  elif t==21:pass
  else:raise ValueError(t)
 rows=[]
 for p,ino in sorted(paths.items()):
  n=nodes[ino];r={k:n[k] for k in ('ino','kind','mode','uid','gid','rdev','size','mtime')};r['path']='/'+p;r['links']=sum(x==ino for x in paths.values());r['xattrs']=[dict(name=k.decode(),bytes=len(v),sha=sha(v)) for k,v in sorted(n['xattrs'].items())]
  if n['kind']=='file':
   r['allocatedLogical']=sum(len(b) for _,b in n['segments']);r['spans']=[dict(offset=a,bytes=len(b),sha=sha(b)) for a,b in n['segments']]
   if n['size']<=1<<20:r['sha']=sha(read(n,0,n['size']))
   else:r['selected']=[dict(offset=off,bytes=64,sha=sha(read(n,off,64))) for off in (0,n['size']//2,n['size']-64)]
  if n['kind']=='symlink':r['targetSHA']=sha(n['target']);r['targetBytes']=len(n['target'])
  rows.append(r)
 roots[root]=(paths,nodes);receipts.append(dict(root=root,parent=parent,rows=rows,cloneRefs=cloneRefs))
print(json.dumps(dict(sourceSHA=m['sourceSHA'],roots=receipts),separators=(',',':')))
