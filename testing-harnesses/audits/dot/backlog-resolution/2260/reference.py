import hashlib,json,os,pathlib,random,tempfile,sys
def enc(v):return json.dumps(v,sort_keys=True,separators=(',',':')).encode()
def digest(b):return hashlib.sha256(b).hexdigest()
def syncdir(p):
 fd=os.open(p,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(fd)
 finally:os.close(fd)
def cut(stage,point):
 if stage==point:os._exit(77)
def durable(p,data,stage="",kind=""):
 fd,name=tempfile.mkstemp(prefix=".tmp-",dir=p.parent)
 try:
  with os.fdopen(fd,"wb") as f:
   f.write(data);f.flush()
   cut(stage,kind+"-written")
   os.fsync(f.fileno())
   cut(stage,kind+"-synced")
  os.replace(name,p)
  cut(stage,kind+"-renamed")
  syncdir(p.parent)
  cut(stage,kind+"-dirsynced")
 finally:
  if os.path.exists(name):os.unlink(name)
def record(root,rec,stage=""):
 b=enc(rec);h=digest(b);p=root/'records'/h
 if not p.exists():durable(p,b,stage,"record")
 else:assert p.read_bytes()==b
 return h,len(b)
def readrec(root,h):
 assert len(h)==64 and all(c in "0123456789abcdef" for c in h)
 b=(root/'records'/h).read_bytes()
 assert digest(b)==h, "record identity"
 return json.loads(b)
def pointer(root):
 p=json.loads((root/'mirror.json').read_bytes())
 assert p['format']=='mirror-checkpoint-v2-reference' and 0<=p['steps']
 return p
def publish(root,old,new,stage="",compact=False):
 if old is None or compact:
  rec={'kind':'base','state':new}
  head,size=record(root,rec,stage);base=head;steps=0
 else:
  prior=pointer(root);meta=dict(new);meta.pop('objects')
  a,b=old['objects'],new['objects']
  rec={'kind':'delta','parent':prior['head'],'base':prior['base'],'meta':meta,
       'put':{k:v for k,v in b.items() if a.get(k)!=v},'del':sorted(k for k in a if k not in b)}
  head,size=record(root,rec,stage);base=prior['base'];steps=prior['steps']+1
 manifest={'format':'mirror-checkpoint-v2-reference','head':head,'base':base,'steps':steps}
 body=enc(manifest);durable(root/'mirror.json',body,stage,"pointer")
 return size+len(body)
def recover(root):
 p=pointer(root);cur=p['head'];chain=[];seen=set()
 while cur!=p['base']:
  assert cur not in seen and len(chain)<p['steps'];seen.add(cur)
  d=readrec(root,cur);assert d['kind']=='delta' and d['base']==p['base'];chain.append(d);cur=d['parent']
 assert len(chain)==p['steps']
 base=readrec(root,cur);assert base['kind']=='base';state=base['state']
 for d in reversed(chain):
  obj=state['objects'].copy()
  for k in d['del']:del obj[k]
  obj.update(d['put']);state=dict(d['meta'],objects=obj)
 return state,seen|{cur}
def verify_cleanup(root,expected):
 got,keep=recover(root);assert got==expected
 for f in (root/'records').iterdir():
  if f.name not in keep:f.unlink()
 syncdir(root/'records')
 for f in root.glob('.tmp-*'):f.unlink()
 syncdir(root)
 assert recover(root)[0]==expected
 return len(keep)
def child(root,old,new,phase,compact=False):
 pid=os.fork()
 if pid==0:
  try:publish(root,old,new,phase,compact);os._exit(0)
  except BaseException:os._exit(99)
 _,st=os.waitpid(pid,0);return os.waitstatus_to_exitcode(st)
files=sorted(p for p in pathlib.Path(sys.argv[1]).rglob('*.go') if p.is_file())[:4096]
assert len(files)==4096
objs={}
for f in files:
 b=f.read_bytes();key=str(f.relative_to(sys.argv[1]));objs[key]={'size':len(b),'sha256':digest(b),'version':digest(key.encode()+b)[:32]}
keys=sorted(objs);vals=[objs[k] for k in keys]
initial={'store':'actual-go-file-model','cursor':'page0','objects':objs,'pending':[],'through':0}
def step(old,n,changes):
 x=old['objects'].copy()
 for j,k in enumerate(changes):
  if (j+n)%23==0:x.pop(k,None)
  else:x[k]=vals[(n*311+j*137)%len(vals)]
 return dict(old,objects=x,cursor=f'page{n}',through=n)
phases=['record-written','record-synced','record-renamed','record-dirsynced','pointer-written','pointer-synced','pointer-renamed','pointer-dirsynced']
rng=random.Random(2260)
with tempfile.TemporaryDirectory() as path:
 root=pathlib.Path(path);(root/'records').mkdir();syncdir(root)
 start=publish(root,None,initial);assert recover(root)[0]==initial
 current=initial;total=full=0
 for n in range(1,11):
  new=step(current,n,[keys[i] for i in rng.sample(range(len(keys)),20)])
  full+=len(enc(new));total+=publish(root,current,new);assert recover(root)[0]==new;current=new
 prepared=step(current,11,keys[70:100])
 for compact in (False,True):
  for phase in phases:
   # Restore a fresh independent prefix, then cut actual worker.
   with tempfile.TemporaryDirectory() as p2:
    r=pathlib.Path(p2);(r/'records').mkdir();publish(r,None,initial)
    publish(r,initial,current)
    code=child(r,current,prepared,phase,compact)
    assert code==77,(phase,code)
    got,keep=recover(r)
    expect=prepared if phase in ('pointer-renamed','pointer-dirsynced') else current
    assert got==expect,(phase,compact)
    verify_cleanup(r,expect)
  print('process cuts',compact,len(phases),'all exact')
 dense=step(current,12,keys[:len(keys)//2])
 # Compact full dense state instead of writing a very broad delta.
 ds=publish(root,current,dense,compact=True);assert recover(root)[0]==dense
 # Unreachable invalid metadata cannot alter the live root; verified cleanup
 # may discard it, while a missing/corrupted committed root is a hard failure.
 orphan=root/'records'/('0'*64);orphan.write_bytes(b'unreferenced')
 assert recover(root)[0]==dense
 live=root/'records'/pointer(root)['head'];exact=live.read_bytes()
 live.unlink()
 try:recover(root);raise RuntimeError('missing live accepted')
 except FileNotFoundError:pass
 durable(live,exact)
 live.write_bytes(exact[:-1])
 try:recover(root);raise RuntimeError('damaged live accepted')
 except AssertionError:pass
 durable(live,exact)
 files_after=verify_cleanup(root,dense);assert files_after==1
 print('unreferenced invalid ignored; committed missing/damaged rejected; exact restore and cleanup')
 print('actual source files',len(files),'body bytes',sum(v['size'] for v in vals),'initial payload',start,'10 full checkpoint bytes',full,'10 linked metadata bytes',total,'dense compact payload',ds,'remaining verified records',files_after)
