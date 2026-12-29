import pathlib,sys,os,stat,base64,json,hashlib,subprocess,struct,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\n')
sources=[('go1.26.0-source-release',base/'zs-go126-3572/go/src'),('go1.27.0-installed-source',base/'zs-dot.xdz0Ui/toolchain/go/src')]
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
assert sha(base/'zs-go126-3572/go1.26.0.src.tar.gz')=='c9132a8a1f6bd2aa4aad1d74b8231d95274950483a4950657ee6c56e6e817790'
def token(s):
 if isinstance(s,str):s=s.encode()
 return struct.pack('<Q',len(s))+s+bytes((-len(s))%8)
objects={};manifests={};orders=[]
for name,src in sources:
 rows=[]
 def walk(p,rel):
  st=p.lstat();key=base64.b64encode(os.fsencode(rel)).decode()
  if stat.S_ISDIR(st.st_mode):
   rows.append(dict(path=key,kind='d'))
   for q in sorted(p.iterdir(),key=lambda q:os.fsencode(q.name)):walk(q,rel+'/'+q.name if rel else q.name)
  elif stat.S_ISLNK(st.st_mode):rows.append(dict(path=key,kind='s',target=base64.b64encode(os.fsencode(os.readlink(p))).decode()))
  else:
   assert stat.S_ISREG(st.st_mode);h=sha(p);k=(h,st.st_size);rows.append(dict(path=key,kind='f',h=h,n=st.st_size,x=bool(st.st_mode&stat.S_IXUSR)))
   if k not in objects:objects[k]=p;orders.append(k)
 walk(src,'');manifests[name]=rows
def file_bytes(p):
 with p.open('rb')as f:
  while b:=f.read(1<<20):yield b
def canonical(rows,counts_only=False):
 stack=[];yield token('nix-archive-1')
 for x in rows:
  name=os.fsdecode(base64.b64decode(x['path']));parent,_,child=name.rpartition('/')
  if name:
   while stack and stack[-1]!=parent:
    z=stack.pop();yield token(')')
    if z:yield token(')')
   assert stack and stack[-1]==parent
   for t in ('entry','(','name',os.fsencode(child),'node'):yield token(t)
  yield token('(');yield token('type')
  if x['kind']=='d':yield token('directory');stack.append(name);continue
  if x['kind']=='s':yield token('symlink');yield token('target');yield token(base64.b64decode(x['target']))
  else:
   yield token('regular')
   if x['x']:yield token('executable');yield token('')
   yield token('contents');n=x['n'];yield struct.pack('<Q',n)
   if counts_only:yield n
   else:yield from file_bytes(objects[(x['h'],n)])
   yield bytes((-n)%8)
  yield token(')')
  if name:yield token(')')
 while stack:
  z=stack.pop();yield token(')')
  if z:yield token(')')
def identity(parts):
 h=hashlib.sha256();n=0
 for b in parts:h.update(b);n+=len(b)
 return dict(raw=n,raw_sha=h.hexdigest())
def compress(parts,want):
 h=hashlib.sha256();n=0
 with tempfile.TemporaryFile(dir=base)as f:
  proc=subprocess.Popen(['zstd','-q','-3','--check','--stream-size='+str(want),'-c'],stdin=subprocess.PIPE,stdout=f)
  for b in parts:h.update(b);n+=len(b);proc.stdin.write(b)
  proc.stdin.close();assert proc.wait()==0 and n==want;f.seek(0);z=hashlib.sha256();c=0
  while b:=f.read(1<<20):z.update(b);c+=len(b)
 return dict(raw=n,raw_sha=h.hexdigest(),compressed=c,compressed_sha=z.hexdigest())
baseline={}
for name,src in sources:
 rows=manifests[name];want=sum(x if isinstance(x,int)else len(x)for x in canonical(rows,True))
 proc=subprocess.Popen([str(root/'usr/bin/nix-store'),'--dump',str(src)],env=env,stdout=subprocess.PIPE)
 def parts():
  while b:=proc.stdout.read(1<<20):yield b
 z=compress(parts(),want);assert proc.wait()==0;proof=identity(canonical(rows));assert proof['raw']==z['raw'] and proof['raw_sha']==z['raw_sha']
 baseline[name]={**z,'nodes':len(rows),'files':sum(x['kind']=='f'for x in rows),'logical':sum(x.get('n',0)for x in rows)}
metadata=json.dumps(manifests,sort_keys=True,separators=(',',':')).encode();meta=compress([metadata],len(metadata));pack_raw=sum(40+n for h,n in objects)
def pack(order):
 for h,n in order:yield bytes.fromhex(h)+struct.pack('<Q',n);yield from file_bytes(objects[(h,n)])
first=compress(pack(orders),pack_raw);digest=compress(pack(sorted(objects)),pack_raw)
sets=[{(x['h'],x['n'])for x in manifests[name]if x['kind']=='f'}for name,_ in sources]
print(json.dumps(dict(sources={n:str(p)for n,p in sources},go126_tar_sha=sha(base/'zs-go126-3572/go1.26.0.src.tar.gz'),baseline=baseline,unique_objects=len(objects),unique_payload=sum(n for h,n in objects),shared_objects=len(sets[0]&sets[1]),shared_bytes=sum(n for h,n in sets[0]&sets[1]),packed_first=first,packed_digest=digest,metadata=meta,first_total=first['compressed']+meta['compressed'],digest_total=digest['compressed']+meta['compressed']),indent=2))
