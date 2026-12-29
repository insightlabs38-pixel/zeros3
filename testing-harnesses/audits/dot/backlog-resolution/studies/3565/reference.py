import pathlib,sys,os,stat,json,hashlib,subprocess,struct,tempfile,base64
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';tmp=base/'zs-nar-pack3565';tmp.mkdir(exist_ok=True)
source=[('original',base/'zs-erofs3448/source'),('holdout',base/'zs-erofs3448/hybrid3495-holdout')]
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
def token(s):
 if isinstance(s,str):s=s.encode()
 return struct.pack('<Q',len(s))+s+bytes((-len(s))%8)
objects={};manifests={};orders=[]
for name,root in source:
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
 walk(root,'');manifests[name]=rows
metadata=json.dumps(manifests,sort_keys=True,separators=(',',':')).encode();(tmp/'manifest.json').write_bytes(metadata)
def write_sparse(f,b):
 if not any(b):f.seek(len(b),1)
 else:f.write(b)
def make_pack(order,name):
 p=tmp/(name+'.raw');idx={}
 with p.open('wb')as f:
  for h,n in order:
   f.write(bytes.fromhex(h)+struct.pack('<Q',n));idx[(h,n)]=f.tell()
   with objects[(h,n)].open('rb')as inp:
    while b:=inp.read(1<<20):write_sparse(f,b)
  f.truncate(f.tell())
 return p,idx
def reconstruct(p,idx,rows):
 h=hashlib.sha256();count=0
 def emit(b):
  nonlocal count
  h.update(b);count+=len(b)
 def tok(s):emit(token(s))
 with p.open('rb')as f:
  root=rows[0];assert root['kind']=='d';tok('nix-archive-1');stack=[]
  for x in rows:
   name=os.fsdecode(base64.b64decode(x['path']));parent,_,child=name.rpartition('/')
   if name:
    while stack and stack[-1]!=parent:
     z=stack.pop();tok(')')
     if z:tok(')')
    assert stack and stack[-1]==parent
    for t in ('entry','(','name',os.fsencode(child),'node'):tok(t)
   tok('(');tok('type')
   if x['kind']=='d':tok('directory');stack.append(name);continue
   if x['kind']=='s':tok('symlink');tok('target');tok(base64.b64decode(x['target']))
   else:
    tok('regular')
    if x['x']:tok('executable');tok('')
    tok('contents');n=x['n'];emit(struct.pack('<Q',n));f.seek(idx[(x['h'],n)]);remaining=n
    while remaining:b=f.read(min(1<<20,remaining));assert b;emit(b);remaining-=len(b)
    emit(bytes((-n)%8))
   tok(')')
   if name:tok(')')
  while stack:
   z=stack.pop();tok(')')
   if z:tok(')')
 return count,h.hexdigest()
def compressed(p,codec):
 cmd=['zstd','-q','-3','--check','-c',str(p)]if codec=='zstd'else ['xz','-6','--threads=1','-c',str(p)]
 proc=subprocess.Popen(cmd,stdout=subprocess.PIPE);n=0;h=hashlib.sha256()
 while b:=proc.stdout.read(1<<20):n+=len(b);h.update(b)
 assert proc.wait()==0;return dict(bytes=n,sha=h.hexdigest())
ref={r['name']:r for r in json.load(open(pathlib.Path(__file__).parent.parent/'3543/out/result.json'))['rows']}
baseline={codec:{name:compressed(d/(name+'.nar'),codec)for name,_ in source}for codec in ('zstd','xz')}
rows=[]
for tag,order in [('first-path',orders),('digest',sorted(objects))]:
 p,idx=make_pack(order,tag);proof={name:reconstruct(p,idx,manifests[name])for name,_ in source}
 assert all(v==(ref[n]['wire'],ref[n]['wire_sha'])for n,v in proof.items())
 compressed_pack={codec:compressed(p,codec)for codec in ('zstd','xz')}
 rows.append(dict(order=tag,pack_raw=p.stat().st_size,pack_alloc=p.stat().st_blocks*512,pack_sha=sha(p),compressed=compressed_pack,reconstructed=proof))
# Compare actual per-tree byte identities separately from physical aliases.
sets=[{(x['h'],x['n'])for x in manifests[name]if x['kind']=='f'}for name,_ in source]
print(json.dumps(dict(unique_files=len(objects),unique_payload=sum(n for h,n in objects),shared_objects=len(sets[0]&sets[1]),shared_payload=sum(n for h,n in sets[0]&sets[1]),total_file_paths=sum(len([x for x in m if x['kind']=='f'])for m in manifests.values()),metadata_raw=len(metadata),metadata_sha=hashlib.sha256(metadata).hexdigest(),metadata_compressed={c:compressed(tmp/'manifest.json',c)for c in ('zstd','xz')},baseline=baseline,rows=rows),indent=2))
