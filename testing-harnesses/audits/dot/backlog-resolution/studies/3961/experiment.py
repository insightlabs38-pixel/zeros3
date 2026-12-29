"""Actual independent local Restic cross-repository rechunking comparison."""
import json,pathlib,subprocess,tempfile,os,secrets,hashlib,sys,shutil
w=pathlib.Path('/workspace/scratch/59970b1bf780');restic=w/'zs-restic3957/restic'
sha=lambda b:hashlib.sha256(b).hexdigest()
def run(trial):
 with tempfile.TemporaryDirectory(prefix='zs-restic3961-',dir=w)as tmp:
  d=pathlib.Path(tmp);src=d/'src';src.mkdir()
  data=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()
  assert sha(data)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
  (src/'engine.go').write_bytes(data)
  (src/'other.go').write_bytes(data[1048576:6291456])
  (src/'small.go').write_bytes(data[0:65536])
  expected={p.name:sha(p.read_bytes())for p in src.iterdir()}
  pw=d/'pw';pw.write_text(secrets.token_hex(24));pw.chmod(0o600)
  def call(name,*args):
   x=subprocess.run([str(restic),'-r',str(d/name),'--password-file',str(pw),'--cache-dir',str(d/'cache'),'--pack-size','4',*args],cwd=d,capture_output=True,env={**os.environ,'GOMAXPROCS':'2'})
   if x.returncode:raise RuntimeError((name,args,x.returncode,x.stderr.decode(errors='replace')[-400:]))
   return x.stdout
  originargs=('--from-repo',str(d/'origin'),'--from-password-file',str(pw))
  call('origin','init','--repository-version','2')
  def poly(name):return sha(str(json.loads(call(name,'cat','config'))['chunker_polynomial']).encode())
  def backup(name):
   raw=call(name,'backup','--force','--json','--host','fixture','--time','2026-12-22 12:00:00','src')
   return next(v for v in map(json.loads,raw.splitlines())if v.get('message_type')=='summary')
  def ids(name,snap):
   todo=[json.loads(call(name,'cat','snapshot',snap))['tree']];seen=set();data=set()
   while todo:
    k=todo.pop()
    if k in seen:continue
    seen.add(k)
    for node in json.loads(call(name,'cat','blob',k))['nodes']:
     if node.get('subtree'):todo.append(node['subtree'])
     data.update(node.get('content')or [])
   return data
  origin=backup('origin');origin_ids=ids('origin',origin['snapshot_id'])
  ans=[]
  for mode in ('aligned','random'):
   args=(*originargs,'--copy-chunker-params')if mode=='aligned'else ()
   call(mode,'init','--repository-version','2',*args)
   assert (poly(mode)==poly('origin'))==(mode=='aligned')
   call(mode,'copy',*originargs,origin['snapshot_id'])
   snaps=json.loads(call(mode,'snapshots','--json'))
   assert len(snaps)==1
   before=ids(mode,snaps[0]['id']);assert before==origin_ids
   b=backup(mode);after=ids(mode,b['snapshot_id'])
   if mode=='aligned':assert after==before
   restored=d/(mode+'-restored');call(mode,'restore',b['snapshot_id'],'--target',str(restored))
   found=list(restored.rglob('engine.go'));assert len(found)==1
   assert {p.name:sha(p.read_bytes())for p in found[0].parent.iterdir()}==expected
   call(mode,'check','--read-data')
   ans.append(dict(mode=mode,poly_equal=poly(mode)==poly('origin'),before=len(before),after=len(after),new_after=len(after-before),common=len(before&after),data_blobs=b['data_blobs'],data_added=b.get('data_added'),data_added_packed=b.get('data_added_packed'),sha=expected))
  return dict(trial=trial,origin_data=len(origin_ids),cases=ans)
if __name__=='__main__':print(json.dumps(run(int(sys.argv[1])),sort_keys=True,separators=(',',':')))
