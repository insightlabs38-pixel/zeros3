import pathlib,sys,os,struct,hashlib,json,subprocess,stat
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';root=d/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(root/'usr/lib/x86_64-linux-gnu')+':'+str(root/'usr/lib/nix'),NIX_STORE_DIR=str(d/'store'),NIX_STATE_DIR=str(d/'state'),NIX_LOG_DIR=str(d/'log'),NIX_CONFIG='experimental-features = nix-command\nsubstituters =\n')
refs=json.load(open(pathlib.Path(__file__).parent.parent/'3543/out/result.json'))['rows']
sha=lambda x:hashlib.file_digest(x.open('rb'),'sha256').hexdigest()
rows=[];all_entries={}
for r in refs:
 p=d/(r['name']+'.nar');source=pathlib.Path(r['source']);size=p.stat().st_size;f=p.open('rb');meta=0;entries={}
 def read(n):
  global meta
  b=f.read(n);assert len(b)==n;meta+=n;return b
 def head():
  n=struct.unpack('<Q',read(8))[0];assert n<=size-f.tell();return n
 def pad(n):
  assert read((-n)%8)==bytes((-n)%8)
 def token():
  n=head();assert n<4097;b=read(n);pad(n);return b
 def want(t):assert token()==t
 def node(path):
  want(b'(');want(b'type');kind=token();q=source/path if path else source;st=q.lstat();name='/'+path
  if kind==b'regular':
   assert stat.S_ISREG(st.st_mode);a=token();exe=a==b'executable'
   if exe:want(b'');a=token()
   assert a==b'contents' and exe==bool(st.st_mode&stat.S_IXUSR);n=head();off=f.tell();assert n==st.st_size
   f.seek(n,1);pad(n);want(b')');entries[name]=dict(type='regular',size=n,narOffset=off,executable=exe)
   # Independent selected archive spans and source whole SHA, no parser reads payload.
   g=hashlib.sha256()
   with p.open('rb')as raw:
    raw.seek(off);remaining=n
    while remaining:b=raw.read(min(65536,remaining));assert b;g.update(b);remaining-=len(b)
   assert g.hexdigest()==sha(q)
  elif kind==b'symlink':
   assert stat.S_ISLNK(st.st_mode);want(b'target');target=token();assert target==os.fsencode(os.readlink(q));want(b')');entries[name]=dict(type='symlink',target=os.fsdecode(target))
  elif kind==b'directory':
   assert stat.S_ISDIR(st.st_mode);entries[name]=dict(type='directory');old=b'';names=[]
   while (k:=token())!=b')':
    assert k==b'entry';want(b'(');want(b'name');nm=token();assert nm>old and nm not in(b'.',b'..')and b'/'not in nm and b'\0'not in nm;old=nm;names.append(nm);want(b'node');node(path+'/'+os.fsdecode(nm)if path else os.fsdecode(nm));want(b')')
   assert names==sorted(os.fsencode(x.name)for x in q.iterdir())
  else:raise AssertionError(kind)
 want(b'nix-archive-1');node('');assert f.tell()==size;f.close()
 official=json.loads(subprocess.check_output([str(root/'usr/bin/nix'),'nar','ls','--json','--recursive',str(p),'/'],env=env,text=True))
 def flatten(n,path):
  typ=n['type'];rec=({k:n[k]for k in ('type','size','narOffset')}|{'executable':bool(n.get('executable',False))}) if typ=='regular' else {'type':typ,**({'target':n['target']}if typ=='symlink'else {})}
  assert rec==entries[path],(path,rec,entries[path])
  for name,z in n.get('entries',{}).items():flatten(z,path.rstrip('/')+'/'+name)
 flatten(official,'/');assert len(entries)==r['paths'];logical=sum(e.get('size',0)for e in entries.values());assert logical==r['logical']
 all_entries[r['name']]=entries
 canon=json.dumps(entries,sort_keys=True,separators=(',',':')).encode()
 rows.append(dict(name=r['name'],paths=len(entries),logical=logical,wire=size,metadata_read=meta,payload_skipped=size-meta,index_sha256=hashlib.sha256(canon).hexdigest(),selected={k:v for k,v in entries.items()if k in('/','/large.bin','/nested/hard.bin','/large-sparse.bin','/repeat.bin','/link','/alias','/file')}))
if len(sys.argv)>2:pathlib.Path(sys.argv[2]).write_text(json.dumps(all_entries,sort_keys=True,separators=(',',':'))+'\n')
print(json.dumps(rows,indent=2))
