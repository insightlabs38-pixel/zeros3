import base64,gzip,hashlib,io,json,pathlib,tarfile
here=pathlib.Path(__file__).resolve().parent/'fixtures';root=pathlib.Path('/workspace/scratch/59970b1bf780')
for name in ['zs-tiledb-deletecon3003','zs-tiledb-deletecon3003-pre-vacuum']:
 p=root/name; raw=io.BytesIO(); inventory=[]
 with tarfile.open(fileobj=raw,mode='w') as t:
  for src in [p]+sorted(p.rglob('*')):
   a=src.relative_to(root).as_posix();i=t.gettarinfo(str(src),a);i.uid=i.gid=i.mtime=0;i.uname=i.gname='';
   if src.is_file():
    b=src.read_bytes();t.addfile(i,io.BytesIO(b));inventory.append([a,len(b),hashlib.sha256(b).hexdigest()])
   else:t.addfile(i)
 data=gzip.compress(raw.getvalue(),mtime=0);parts=[]
 for j in range(0,len(data),40000):
  b=data[j:j+40000];f=f'{name}.{j//40000:03d}.b64';(here/f).write_bytes(base64.encodebytes(b));parts.append(dict(file=f,sha256=hashlib.sha256(b).hexdigest()))
 m=dict(name=name,bytes=len(data),sha256=hashlib.sha256(data).hexdigest(),parts=parts,inventory=inventory);(here/(name+'.json')).write_text(json.dumps(m,indent=2)+'\n');print(name,len(data),len(inventory),m['sha256'])
