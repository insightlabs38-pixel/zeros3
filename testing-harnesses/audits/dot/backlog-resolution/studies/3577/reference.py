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

# Two actual manifests, exact path-by-path reconstruction of target from baseline.
a,b=(manifests[x[0]]for x in sources);old={r['path']:r for r in a};new={r['path']:r for r in b}
removed=sorted(old.keys()-new.keys());added=sorted(new.keys()-old.keys());changed=sorted(k for k in old.keys()&new.keys() if old[k]!=new[k]);same=len(old.keys()&new.keys())-len(changed)
def canonical_json(x):return json.dumps(x,sort_keys=True,separators=(',',':')).encode()
delta=dict(removed=removed,put=[new[k]for k in added+changed])
r=dict(old)
for k in delta['removed']:del r[k]
for row in delta['put']:r[row['path']]=row
# NAR traversal sorts raw names, not base64 or naive lexical whole paths.
children={}
for k,x in r.items():
 raw=base64.b64decode(k)
 if raw:
  parent,_,leaf=raw.rpartition(b'/');children.setdefault(parent,[]).append((leaf,raw))
ordered=[]
def visit(raw):
 row=r[base64.b64encode(raw).decode()];ordered.append(row)
 if row['kind']=='d':
  for _,child in sorted(children.get(raw,[])):visit(child)
visit(b'');assert ordered==b
a_id=identity(canonical(a));b_id=identity(canonical(ordered))
prior=json.load(open(pathlib.Path(__file__).parent/'../3572/out/result.json'))
assert a_id['raw_sha']==prior['baseline'][sources[0][0]]['raw_sha'] and b_id['raw_sha']==prior['baseline'][sources[1][0]]['raw_sha']
az=canonical_json(a);bz=canonical_json(b);dz=canonical_json(delta);both=canonical_json(manifests)
out={}
for name,raw in [('baseline',az),('target',bz),('delta',dz),('both',both)]:out[name]=compress([raw],len(raw))
# Actual stable path content vs metadata-only and payload reuse (including renames/adds).
old_payload={(x['h'],x['n']) for x in a if x['kind']=='f'}
reused=0;reused_bytes=0;new_payload=set()
for k in added+changed:
 x=new[k]
 if x['kind']=='f':
  q=(x['h'],x['n'])
  if q in old_payload:reused+=1;reused_bytes+=x['n']
  else:new_payload.add(q)
print(json.dumps(dict(unchanged=same,removed=len(removed),added=len(added),changed=len(changed),old_nodes=len(old),new_nodes=len(new),added_changed_reusing_payload_paths=reused,reused_payload_path_bytes=reused_bytes,unique_new_payload=len(new_payload),unique_new_payload_bytes=sum(n for h,n in new_payload),proof=[a_id,b_id],compression=out),indent=2))
