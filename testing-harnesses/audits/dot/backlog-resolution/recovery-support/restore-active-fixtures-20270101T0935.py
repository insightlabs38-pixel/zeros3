"""Missing-only restoration of exact frozen public evidence, not live API recapture."""
import argparse,concurrent.futures,hashlib,json,os,pathlib,subprocess,tarfile,tempfile,time,urllib.parse,urllib.request
R=pathlib.Path(__file__).resolve().parents[1]
manifest=json.loads((R/'recovery-support/active-fixtures-20270101T0935.json').read_text())
p=argparse.ArgumentParser()
p.add_argument('--revision',default='audit/dot',help='immutable verified audit/dot commit preferred')
p.add_argument('--check-only',action='store_true')
p.add_argument('--with-owner243',action='store_true')
p.add_argument('--toolchain',type=pathlib.Path,help='only install pinned toolchain here if the existing go binary is missing')
args=p.parse_args()
def check(b,f):
 assert len(b)==f['bytes'] and hashlib.sha256(b).hexdigest()==f['sha256'],f['path']
 assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==f['git'],f['path']
def restore(pair):
 f,revision,remote=pair;rel=pathlib.PurePosixPath(f['path'])
 if rel.is_absolute() or '..' in rel.parts:raise ValueError(rel)
 q=R/rel
 if q.exists():check(q.read_bytes(),f);return {'path':str(rel),'status':'exact present'}
 if args.check_only:raise FileNotFoundError(q)
 url='https://raw.githubusercontent.com/'+manifest['repo']+'/'+urllib.parse.quote(revision,safe='/')+'/'+urllib.parse.quote(remote,safe='/')
 for attempt in range(4):
  try:
   with urllib.request.urlopen(url,timeout=120) as resp:b=resp.read(f['bytes']+1)
   check(b,f);break
  except (OSError,AssertionError):
   if attempt==3:raise
   time.sleep(attempt+1)
 q.parent.mkdir(parents=True,exist_ok=True)
 with tempfile.NamedTemporaryFile(dir=q.parent,prefix=q.name+'.restore.',delete=False) as out:
  out.write(b);out.flush();os.fsync(out.fileno());tmp=pathlib.Path(out.name)
 try:
  if q.exists():check(q.read_bytes(),f)
  else:os.replace(tmp,q)
 finally:
  tmp.unlink(missing_ok=True)
 return {'path':str(rel),'status':'restored exact'}
todo=[(f,f.get('archive_revision',args.revision),manifest['remote_prefix']+f.get('archive_path',f['path'])) for f in manifest['files']]
for f in manifest['owners']:
 if f['path'].startswith('owner243/') and not args.with_owner243:continue
 todo.append((f,f['revision'],f['remote_path']))
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
 for item in pool.map(restore,todo):print(json.dumps(item),flush=True)
if args.toolchain:
 path=args.toolchain.resolve();binary=path/'go/bin/go'
 if binary.exists():
  version=subprocess.check_output([str(binary),'version'],text=True).strip()
  assert version=='go version go1.27.0 linux/amd64',version
  print(json.dumps(dict(toolchain=str(path),status='exact version present')))
 else:
  if args.check_only:raise FileNotFoundError(binary)
  if (path/'go').exists():raise RuntimeError('incomplete existing toolchain: preserve, do not overwrite')
  path.mkdir(parents=True,exist_ok=True);g=manifest['go']
  with tempfile.TemporaryDirectory(dir=path,prefix='go-recovery-') as t:
   arc=pathlib.Path(t)/g['filename'];h=hashlib.sha256();n=0
   with urllib.request.urlopen(g['url'],timeout=180) as response,arc.open('wb') as w:
    while True:
     b=response.read(1<<20)
     if not b:break
     n+=len(b)
     if n>g['bytes']:raise ValueError('toolchain too large')
     h.update(b);w.write(b)
   assert n==g['bytes'] and h.hexdigest()==g['sha256'],'official Go archive differs'
   with tarfile.open(arc,'r:gz') as source:source.extractall(t,filter='data')
   os.rename(pathlib.Path(t)/'go',path/'go')
  assert subprocess.check_output([str(binary),'version'],text=True).strip()=='go version go1.27.0 linux/amd64'
  print(json.dumps(dict(toolchain=str(path),status='restored pinned archive')))
