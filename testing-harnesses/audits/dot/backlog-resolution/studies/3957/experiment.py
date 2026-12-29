"""Actual restic 0.20.0 snapshot pack membership with independent tree+index traversal.
Entirely local owned disposable repositories. No password/key or encrypted raw pack published.
"""
import sys,os,pathlib,json,hashlib,shutil,tempfile,subprocess,re,collections,secrets,stat
base=pathlib.Path(__file__).resolve().parents[1]
workspace=pathlib.Path('/workspace/scratch/59970b1bf780')
restic=workspace/'zs-restic3957/restic'
sha=lambda b:hashlib.sha256(b).hexdigest()
def digest_file(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
def manifest(root):
 out={};keys={}
 for p in sorted(root.rglob('*')):
  rel=str(p.relative_to(root));s=p.lstat()
  if p.is_symlink():out[rel]={'type':'symlink','target':os.readlink(p)}
  elif p.is_file():
   k=(s.st_dev,s.st_ino);first=keys.setdefault(k,rel)
   out[rel]={'type':'file','sha':digest_file(p),'bytes':s.st_size,'mode':stat.S_IMODE(s.st_mode),'link':first}
  elif p.is_dir():out[rel]={'type':'dir','mode':stat.S_IMODE(s.st_mode)}
 return out
def run(trial):
 srcRoot=workspace/'zs-workset3718/source';sourceManifest=json.loads((base/'3718/out/manifest.json').read_text())
 selected=[p for i,p in enumerate(sourceManifest)if i%4==0]
 with tempfile.TemporaryDirectory(prefix='zs-restic3957-',dir=workspace)as td:
  d=pathlib.Path(td);src=d/'src';src.mkdir()
  for k in selected:
   p=srcRoot/k['path'];assert p.stat().st_size==k['size'] and digest_file(p)==k['sha']
   out=src/k['path'];out.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(p,out)
  engine=pathlib.Path('/tmp/zs-base235/zeros3.go');shutil.copy2(engine,src/'owner.go')
  os.link(src/'owner.go',src/'owner-alias.go');(src/'owner-symlink').symlink_to('owner.go')
  pw=d/'pw';pw.write_text(secrets.token_hex(24));pw.chmod(0o600)
  repo=d/'repo';cache=d/'cache'
  def call(*args,expect=True):
   cmd=[str(restic),'-r',str(repo),'--password-file',str(pw),'--cache-dir',str(cache),'--pack-size','4',*args]
   x=subprocess.run(cmd,capture_output=True,cwd=d,env={**os.environ,'GOMAXPROCS':'2'},check=False)
   if expect and x.returncode:raise RuntimeError((args,x.returncode,x.stderr.decode(errors='replace')[-400:]))
   return x
  call('init','--repository-version','2')
  snaps=[];manifests=[]
  for n in range(3):
   if n==1:
    with (src/'owner.go').open('r+b')as f:f.seek(100000);f.write(engine.read_bytes()[200000:216384])
    (src/'__future__.py').unlink(missing_ok=True)
    (src/'new-actual.go').write_bytes(engine.read_bytes()[300000:500000])
   if n==2:
    (src/'new-actual.go').rename(src/'renamed.go')
    (src/'owner-alias.go').unlink()
    with (src/'owner.go').open('ab')as f:f.write(engine.read_bytes()[800000:900000])
   m=manifest(src);manifests.append(m)
   x=call('backup','--json','--host','fixture','--time',f'2026-12-{20+n} 12:00:00','src')
   log=[json.loads(l)for l in x.stdout.splitlines() if l.strip()]
   result=next(i for i in log if i.get('message_type')=='summary')
   snaps.append(result['snapshot_id'])
  def ids(v):return [k for k in v.decode().split()if re.fullmatch('[0-9a-f]{64}',k)]
  indexmap=collections.defaultdict(set);indexIds=ids(call('list','index').stdout)
  for i in indexIds:
   doc=json.loads(call('cat','index',i).stdout)
   for pack in doc['packs']:
    for blob in pack['blobs']:indexmap[blob['type'],blob['id']].add(pack['id'])
  out=[];seenPacks=set()
  for n,snap in enumerate(snaps):
   doc=json.loads(call('cat','snapshot',snap).stdout);todo=[doc['tree']];seen=set();data=set()
   while todo:
    t=todo.pop()
    if t in seen:continue
    seen.add(t);v=json.loads(call('cat','blob',t).stdout)
    for node in v['nodes']:
     if node.get('subtree'):todo.append(node['subtree'])
     data.update(node.get('content')or [])
   refs={('tree',x)for x in seen}|{('data',x)for x in data}
   assert all(indexmap[x]for x in refs)
   expected=set.union(*(indexmap[x]for x in refs))
   actual=set(ids(call('list','packs',snap).stdout))
   assert actual==expected,(n,len(actual),len(expected),len(actual^expected))
   packrows=[]
   for k in sorted(actual):
    p=repo/'data'/k[:2]/k;assert digest_file(p)==k
    packrows.append(dict(id=k,size=p.stat().st_size,allocated=p.stat().st_blocks*512))
   target=d/f'restore-{n}';call('restore',snap,'--target',str(target))
   # Snapshot paths are absolute on disk. Restore may include that prefix; locate source root by actual unique fixture.
   candidates=[p.parent for p in target.rglob('owner.go')];assert len(candidates)==1
   got=manifest(candidates[0]);assert got==manifests[n],(len(got),len(manifests[n]),set(got)^set(manifests[n]))
   shutil.rmtree(target)
   out.append(dict(n=n,snapshot=snap,tree_blobs=len(seen),data_blobs=len(data),packs=packrows,previous_pack_overlap=len(actual&seenPacks),new_packs=len(actual-seenPacks),pack_bytes=sum(p['size']for p in packrows),manifest_sha=sha(json.dumps(got,sort_keys=True,separators=(',',':')).encode()),files=len(got)))
   seenPacks=actual
  check=call('check','--read-data')
  return dict(trial=trial,version=restic.stat().st_size,binary_sha=digest_file(restic),source_count=len(selected),snapshots=out,check=check.returncode)
if __name__=='__main__':print(json.dumps(run(int(sys.argv[1])),sort_keys=True,separators=(',',':')))
