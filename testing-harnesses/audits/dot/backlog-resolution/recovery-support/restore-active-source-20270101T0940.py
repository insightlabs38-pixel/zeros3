"""Restore only the frozen active native queue's source and qualified parents."""
import argparse,pathlib,hashlib,json,urllib.request,urllib.parse,concurrent.futures,tempfile,os,time
R=pathlib.Path(__file__).resolve().parents[1]
p=argparse.ArgumentParser();p.add_argument('--revision',required=True,help='exact verified commit containing this catalog');p.add_argument('--check-only',action='store_true');p.add_argument('--catalog',default='recovery-support/active-source-catalog-20270101T0940.json');args=p.parse_args();m=json.loads((R/args.catalog).read_text())
def check(b,f):
 assert len(b)==f['bytes'] and hashlib.sha256(b).hexdigest()==f['sha256'],f['path']
 assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==f['git'],f['path']
def restore(f):
 rel=pathlib.PurePosixPath(f['path']);assert not rel.is_absolute() and '..' not in rel.parts
 q=R/rel
 if q.exists():check(q.read_bytes(),f);return {'path':str(rel),'status':'exact present'}
 if args.check_only:raise FileNotFoundError(q)
 u='https://raw.githubusercontent.com/'+m['repo']+'/'+urllib.parse.quote(args.revision,safe='/')+'/'+urllib.parse.quote(m['prefix']+str(rel),safe='/')
 for i in range(4):
  try:
   with urllib.request.urlopen(u,timeout=60) as r:b=r.read(f['bytes']+1)
   check(b,f);break
  except (OSError,AssertionError):
   if i==3:raise
   time.sleep(i+1)
 q.parent.mkdir(parents=True,exist_ok=True)
 with tempfile.NamedTemporaryFile(dir=q.parent,prefix=q.name+'.restore.',delete=False) as out:out.write(b);out.flush();os.fsync(out.fileno());tmp=pathlib.Path(out.name)
 try:
  if q.exists():check(q.read_bytes(),f)
  else:os.replace(tmp,q)
 finally:tmp.unlink(missing_ok=True)
 return {'path':str(rel),'status':'restored exact'}
with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
 for result in pool.map(restore,m['files']):print(json.dumps(result),flush=True)
