"""Official read-only subvolume discovery and per-root actual data restore."""
import pathlib,sys,os,hashlib,json,subprocess,tempfile,re
root=pathlib.Path(sys.argv[1]).absolute();tool=pathlib.Path(sys.argv[2]).absolute()/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8');sha=lambda b:hashlib.sha256(b).hexdigest()
q=json.load(open('studies/4636/out/result.json'));img=root/q['file'];assert sha(img.read_bytes())==q['sourceSHA']
def run(*args):return subprocess.run([str(tool/'usr/bin/btrfs'),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
listing=run('restore','-l',img).decode();rootdump=run('inspect-internal','dump-tree','-t','root',img)
expected={5:'',256:'/alpha',257:'/alpha/nested',258:'/beta'};rows=[]
for rid,prefix in expected.items():
 with tempfile.TemporaryDirectory(dir=root) as d:
  out=pathlib.Path(d);run('restore','-r',rid,img,out);want=[]
  for x in q['files']:
   path=x['path'];owner=max((r for r,p in expected.items() if path.startswith(p+'/')),key=lambda r:len(expected[r])); 
   if not path.startswith(prefix+"/"):continue
   rel=path[len(prefix):].lstrip('/');actual=(out/rel).read_bytes();assert len(actual)==x['size'] and sha(actual)==x['sha'];want.append(dict(path=path,relative=rel,owner=owner,size=len(actual),sha=sha(actual)))
  got=sorted(str(p.relative_to(out)) for p in out.rglob('*') if p.is_file());assert got==sorted(x['relative'] for x in want),(rid,got,want);rows.append(dict(root=rid,prefix=prefix,files=want,dumpSHA=sha(run('inspect-internal','dump-tree','-t',str(rid),img))))
print(json.dumps(dict(sourceSHA=q['sourceSHA'],rootDumpSHA=sha(rootdump),listSHA=sha(listing.encode()),rows=rows),separators=(',',':')))
