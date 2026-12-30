"""External TSK on actual UFS1 producer and explicit actual UFS2 fallback-boundary refusal."""
import pathlib,sys,json,hashlib,os,subprocess,re
root=pathlib.Path(sys.argv[1]).absolute();tool=pathlib.Path(sys.argv[2]).absolute()/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',TZ='UTC');sha=lambda b:hashlib.sha256(b).hexdigest()
def run(name,*args):return subprocess.check_output([str(tool/'usr/bin'/name),*map(str,args)],env=env,stderr=subprocess.PIPE)
rows=[]
for q in json.load(open('studies/4625/out/result.json'))['rows']:
 p=root/q['file'];assert sha(p.read_bytes())==q['sourceSHA'];args=['-f',f'ufs{q["version"]}']
 if q['version']==2:
  proc=subprocess.run([str(tool/'usr/bin/fsstat'),*args,str(p)],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE);assert proc.returncode!=0 and b'No UFS Magic Found' in proc.stderr
  rows.append(dict(file=q['file'],fileSHA=q['sourceSHA'],version=2,status='external-standard-superblock-refused',stderr=proc.stderr.decode().strip()));continue
 fs=run('fsstat',*args,p).decode();listing=run('fls',*args,'-r','-p',p).decode();ns=[dict(type='d/d',inode=2,path='/')]+[dict(type=x[0],inode=int(x[1]),path='/'+x[2]) for line in listing.splitlines() if (m:=re.match(r'([a-zA-Z]/[a-zA-Z]) (\d+):\s+(.*)',line)) and (x:=m.groups()) and x[0]!='V/V'];got={x['path']:x for x in ns}
 want={x['path']:x for x in q['files']};assert set(want)=={x['path'] for x in ns if x['type']=='r/r'};assert got['/alias']['inode']==got['/tiny']['inode'];selected=[]
 for k,w in want.items():
  n=got[k]['inode'];b=run('icat',*args,p,n);assert len(b)==w['bytes'] and sha(b)==w['sha'];selected.append(dict(path=k,inode=n,bytes=len(b),sha=sha(b)))
 for x in q['links']:
  n=got[x['path']]['inode'];z=run('istat',*args,p,n).decode();t=re.search(r'^symbolic link to: (.*)',z,re.M).group(1).encode();other=run('icat',*args,p,n);assert sha(t)==x['targetSHA'];selected.append(dict(path=x['path'],inode=n,targetSHA=sha(t),targetBytes=len(t),icatSHA=sha(other),icatExact=other==t))
 rows.append(dict(file=q['file'],fileSHA=q['sourceSHA'],version=1,status='exact',fsstat=fs,namespace=ns,selected=selected))
print(json.dumps(dict(rows=rows),separators=(',',':')))
