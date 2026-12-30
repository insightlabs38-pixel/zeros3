"""External TSK original BSD-label UFS1/2, including MBR-contained source."""
import pathlib,sys,json,hashlib,os,subprocess,re
root=pathlib.Path(sys.argv[1]).absolute();tool=root/'root';env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',TZ='UTC');sha=lambda b:hashlib.sha256(b).hexdigest();pins={x['file']:x for x in json.load(open('studies/4614/out/acquire.txt'))}
def run(name,*args):return subprocess.check_output([str(tool/'usr/bin'/name),*map(str,args)],env=env,stderr=subprocess.PIPE)
rows=[]
for name,version,off in [('ufs1.raw',1,16),('ufs2.raw',2,16),('ufs1_in_mbr.raw',1,144)]:
 p=root/name;assert sha(p.read_bytes())==pins[name]['sha'];args=['-o',off,'-f',f'ufs{version}'];fs=run('fsstat',*args,p).decode();listing=run('fls',*args,'-r','-p',p).decode();entries=[]
 for typ,n,path in [('d/d',2,'/')]+[(x[0],int(x[1]),'/'+x[2]) for line in listing.splitlines() if (m:=re.match(r'([a-zA-Z]/[a-zA-Z]) (\d+):\s+(.*)',line)) and (x:=m.groups()) and x[0]!='V/V']:
  z=run('istat',*args,p,n).decode();assert f'inode: {n}' in z and 'Allocated' in z;uid,gid=map(int,re.search(r'uid / gid: (\d+) / (\d+)',z).groups());size=int(re.search(r'^size: (\d+)',z,re.M).group(1));mode=re.search(r'^mode: (.*)',z,re.M).group(1);links=int(re.search(r'^num of links: (\d+)',z,re.M).group(1));row=dict(inode=n,path=path,type=typ,size=size,uid=uid,gid=gid,mode=mode,links=links)
  if typ=='r/r':b=run('icat',*args,p,n);assert len(b)==size;row.update(sha=sha(b))
  if typ=='l/l':
   t=re.search(r'^symbolic link to: (.*)',z,re.M).group(1).encode();assert len(t)==size;other=run('icat',*args,p,n);row.update(targetSHA=sha(t),targetBytes=len(t),icatSHA=sha(other),icatExact=(other==t))
  entries.append(row)
 rows.append(dict(file=name,fileSHA=pins[name]['sha'],version=version,base=off*512,fsstat=fs,entries=entries))
print(json.dumps(dict(rows=rows),separators=(',',':')))
