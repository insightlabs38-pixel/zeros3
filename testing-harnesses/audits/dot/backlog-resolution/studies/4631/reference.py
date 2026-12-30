"""External official Btrfs restore/check and actual raw tree dump references."""
import pathlib,sys,json,hashlib,subprocess,os,tempfile,stat
root=pathlib.Path(sys.argv[1]).absolute();tool=pathlib.Path(sys.argv[2]).absolute()/'root';sha=lambda b:hashlib.sha256(b).hexdigest();env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
def run(*args):return subprocess.run([str(tool/'usr/bin/btrfs'),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
def hashfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
rows=[]
for q in json.load(open('studies/4630/out/result.json'))['rows']:
 img=root/q['file'];assert hashfile(img)==q['sourceSHA'];data=[]
 with tempfile.TemporaryDirectory(dir=root) as d:
  out=pathlib.Path(d);log=run('restore','-S','-x',img,out)
  for x in q['files']:
   p=out/x['path'].lstrip('/');r=p.read_bytes();assert len(r)==x['size'] and sha(r)==x['sha'];data.append(dict(path=x['path'],size=len(r),sha=sha(r),actualAllocated=p.stat().st_blocks*512))
  symlink=os.readlink(out/'link');assert sha(symlink.encode())==q['linkSHA'];attr=os.getxattr(out/'nested/file-000','user.control');assert sha(attr)==q['xattrSHA'];hardlink=os.stat(out/'tiny').st_ino==os.stat(out/'alias').st_ino
  check=run('check','--readonly',img)
  dumps={}
  for tree in ('chunk','root','fs','csum'):
   raw=run('inspect-internal','dump-tree','-t',tree,img);dumps[tree]=dict(sha=sha(raw),bytes=len(raw))
  rows.append(dict(file=q['file'],fileSHA=q['sourceSHA'],data=data,linkSHA=sha(symlink.encode()),xattrSHA=sha(attr),restoredHardlink=hardlink,treeDumps=dumps,checkPassed=True))
print(json.dumps(dict(rows=rows),separators=(',',':')))
