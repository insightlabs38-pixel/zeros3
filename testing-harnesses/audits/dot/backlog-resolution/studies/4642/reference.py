"""External ext4, Btrfs conversion and reversible logical restoration."""
import pathlib,sys,os,hashlib,json,subprocess,tempfile
root=pathlib.Path(sys.argv[1]).absolute();et=pathlib.Path(sys.argv[2]).absolute()/'root';bt=pathlib.Path(sys.argv[3]).absolute()/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(et/'usr/lib/x86_64-linux-gnu')+':'+str(bt/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8');sha=lambda b:hashlib.sha256(b).hexdigest()
q=json.load(open('studies/4641/out/result.json'))
def hfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
def run(e,*a):return subprocess.run([str(e),*map(str,a)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
ext=root/'source.ext4';btrfs=root/'converted.btrfs';assert hfile(ext)==q['images'][0]['sha'] and hfile(btrfs)==q['images'][1]['sha']
rows=[]
with tempfile.TemporaryDirectory(dir=root) as d:
 out=pathlib.Path(d);restore=out/'restored';restore.mkdir();run(bt/'usr/bin/btrfs','restore','-r','5',btrfs,restore)
 for x in q['files']:
  name=x['path'].lstrip('/');p=out/('ext-'+name);run(et/'usr/sbin/debugfs','-R',f'dump {x["path"]} {p}',ext);a=restore/name
  assert p.stat().st_size==a.stat().st_size==x['size'] and hfile(p)==hfile(a)==x['sha'];rows.append(dict(path=x['path'],size=x['size'],sha=x['sha'],extAllocated=p.stat().st_blocks*512,btrfsAllocated=a.stat().st_blocks*512))
 # Actual rollback on a separate scratch copy only; equality of dead-space bytes is measured, not required.
 rollback=out/'rollback.ext4';subprocess.run(['cp','--sparse=always',str(btrfs),str(rollback)],check=True);run(bt/'usr/bin/btrfs-convert','-r',rollback);run(et/'usr/sbin/e2fsck','-fn',rollback)
 rollbackSHA=hfile(rollback)
 for x in q['files']:
  p=out/('rollback-'+x['path'].lstrip('/'));run(et/'usr/sbin/debugfs','-R',f'dump {x["path"]} {p}',rollback);assert p.stat().st_size==x['size'] and hfile(p)==x['sha']
 print(json.dumps(dict(rows=rows,rollbackSHA=rollbackSHA,rollbackFullExact=rollbackSHA==q['images'][0]['sha'],rollbackLogicalExact=True),separators=(',',':')))
