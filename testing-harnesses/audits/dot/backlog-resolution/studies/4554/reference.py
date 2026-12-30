"""Original public dfVFS NTFS nested namespace and exact stream digest, no content disclosure."""
import pathlib,sys,json,hashlib,subprocess,os
tools=pathlib.Path(sys.argv[1])/'root';root=pathlib.Path(sys.argv[2]);sha=lambda b:hashlib.sha256(b).hexdigest();env=dict(os.environ,LD_LIBRARY_PATH=str(tools/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
def run(name,*args):return subprocess.check_output([str(tools/'usr/bin'/name),*map(str,args)],env=env,stderr=subprocess.PIPE)
rows=[]
for q in json.load(open('studies/4553/out/acquire.txt')):
 if not q['file'].startswith('ntfs'):continue
 image=root/q['file'];assert sha(image.read_bytes())==q['sha'];listing=run('ntfsls','-i','-a','-R','-F',image).decode();short=run('ntfsls','-i','-a','-R','-F','-x',image).decode();parent='';entries=[]
 for line in listing.splitlines():
  if not line:continue
  if line.endswith(':'):parent=line[:-1].rstrip('/');continue
  ino,name=line.split(maxsplit=1);isdir=name.endswith('/');name=name.rstrip('/')
  if name in ('.','..'):continue
  path=parent+'/'+name;row=dict(inode=int(ino),path=path,directory=isdir)
  # Public synthetic reparse object is deliberately not followed.
  if name=='a_link':row['status']='opaque-special-held'
  elif not isdir:
   raw=run('ntfscat',image,path);row.update(bytes=len(raw),sha=sha(raw),status='exact')
  entries.append(row)
 rows.append(dict(file=q['file'],fileSHA=q['sha'],listing=listing,shortListing=short,entries=entries))
print(json.dumps(dict(rows=rows,files=len(rows),entries=sum(len(r['entries']) for r in rows)),separators=(',',':')))
