"""Independent filesystem process-cut reference, not native ZeroS3 authority."""
import hashlib,json,os,pathlib,signal,subprocess,sys,tempfile
def h(x):return hashlib.sha256(x).hexdigest()
def syncdir(p):
 f=os.open(p,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(f)
 finally:os.close(f)
def write(p,b):
 with open(p,'wb') as f:f.write(b);f.flush();os.fsync(f.fileno())
def canonical(x):return json.dumps(x,sort_keys=True,separators=(',',':')).encode()
def seal(records):
 b=canonical(records);return canonical({'records':records,'sha':h(b)})
def readcat(root):
 g=json.loads((root/'CURRENT').read_bytes())
 assert h(canonical(g['records']))==g['sha']
 return g['records']
def stagepath(root,key):return root/'stage'/key
def livepath(root,key):return root/'live'/key
def init(root):
 (root/'stage').mkdir();(root/'live').mkdir()
 write(root/'CURRENT',seal({}));syncdir(root)
def cut(name,target):
 if name==target:
  print(name,flush=True)
  signal.pause()
def setcurrent(root,records,target):
 p=root/'CURRENT.tmp';write(p,seal(records));cut('catalog-staged',target)
 os.replace(p,root/'CURRENT');cut('catalog-renamed',target)
 syncdir(root);cut('catalog-durable',target)
def add(root,key,data,target):
 p=stagepath(root,key);write(p,data);syncdir(root/'stage');cut('root-staged',target)
 records=readcat(root);assert key not in records
 records[key]={'status':'live','sha':h(data),'bytes':len(data)}
 setcurrent(root,records,target)
 os.replace(p,livepath(root,key));syncdir(root/'stage');syncdir(root/'live');cut('root-installed',target)
def drop(root,key,target):
 records=readcat(root);assert records[key]['status']=='live'
 records[key]['status']='removed';setcurrent(root,records,target)
 livepath(root,key).unlink();syncdir(root/'live');cut('root-unlinked',target)
def recover(root):
 # Directory enumeration alone is never authority. Uncommitted stages
 # remain unreferenced, not installed. Tombstoned files are not admitted.
 records=readcat(root);states={}
 for k,r in records.items():
  if r['status']=='removed':
   states[k]='removed';continue
  p,q=livepath(root,k),stagepath(root,k)
  good=lambda p:p.exists() and p.stat().st_size==r['bytes'] and h(p.read_bytes())==r['sha']
  if good(p):states[k]='live';continue
  if good(q):
   os.replace(q,p);syncdir(root/'stage');syncdir(root/'live');states[k]='installed';continue
  states[k]='missing-committed'
 return states
def child(root,mode,key,target,source):
 root=pathlib.Path(root);data=pathlib.Path(source).read_bytes()[:4096]
 if mode=='add':add(root,key,data,target)
 else:drop(root,key,target)
 raise AssertionError('cut not reached')
def run(source):
 data=pathlib.Path(source).read_bytes()[:4096];key='volume-a-incarnation-1-gen-1'
 for mode,cuts in [('add',['root-staged','catalog-staged','catalog-renamed','catalog-durable','root-installed']),('drop',['catalog-staged','catalog-renamed','catalog-durable','root-unlinked'])]:
  for target in cuts:
   with tempfile.TemporaryDirectory(prefix='zs-root-catalog-cut-') as d:
    root=pathlib.Path(d);init(root)
    if mode=='drop':add(root,key,data,'none')
    p=subprocess.Popen([sys.executable,__file__,'child',str(root),mode,key,target,source],stdout=subprocess.PIPE,text=True)
    assert p.stdout.readline().strip()==target
    os.kill(p.pid,signal.SIGKILL);assert p.wait()==-signal.SIGKILL
    state=recover(root).get(key)
    if mode=='add':
     if target in ('root-staged','catalog-staged'):assert state is None
     elif target=='root-installed':assert state=='live'
     else:assert state in ('live','installed')
    elif target=='catalog-staged':assert state=='live'
    else:assert state=='removed'
    if state in ('live','installed'):assert livepath(root,key).read_bytes()==data
    print(mode,target,'kill',p.returncode,'state',state,flush=True)
 with tempfile.TemporaryDirectory(prefix='zs-root-catalog-proofs-')as d:
  root=pathlib.Path(d);init(root);add(root,key,data,'none')
  livepath(root,key).unlink();syncdir(root/'live')
  assert recover(root)[key]=='missing-committed'
  write(livepath(root,key),b'wrong');assert recover(root)[key]=='missing-committed'
  # An explicit newer incarnation can be restored without adopting
  # a stale file under the old tombstone.
  records=readcat(root);records[key]['status']='removed';setcurrent(root,records,'none')
  key2='volume-a-incarnation-2-gen-1';add(root,key2,data,'none')
  assert recover(root)=={key:'removed',key2:'live'}
  print('missing/corrupt committed distinct from tombstone; explicit new incarnation exact')
if __name__=='__main__':
 if sys.argv[1]=='child':child(*sys.argv[2:])
 else:run(sys.argv[1])
