import pathlib,sys,subprocess,os,tarfile,hashlib,json,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448/sparse3467';src=d/'source'
sha=lambda b:hashlib.sha256(b).hexdigest()
def normalize(p):
 with p.open('r+b')as f:
  offset=0;found=0
  while offset<p.stat().st_size:
   f.seek(offset);h=bytearray(f.read(512))
   if h==bytes(512):break
   size=int(h[124:136].split(b'\0')[0].strip()or b'0',8);name=h[:100].split(b'\0')[0]
   if b'GNUSparseFile.' in name:
    suffix=name.split(b'/',1)[-1];suffix=name.rsplit(b'/',1)[-1];new=b'GNUSparseFile.0/'+suffix
    h[:100]=new+b'\0'*(100-len(new));h[148:156]=b'        ';h[148:156]=('%06o'%sum(h)).encode()+b'\0 ';f.seek(offset);f.write(h);found+=1
   offset+=512+((size+511)//512)*512
  assert found==1
def produce(p):
 subprocess.run(['tar','--format=pax','--sparse','--sort=name','--mtime=@1610000000','--owner=0','--group=0','--numeric-owner','--pax-option=exthdr.name=%d/PaxHeaders/%f,delete=atime,delete=ctime','-C',str(src),'-cf',str(p),'.'],check=True);normalize(p)
 with tarfile.open(p)as t:
  sparse=t.getmember('./sparse.bin');plain=t.getmember('./plain.txt');body=t.extractfile(sparse);assert body is not None
  h=hashlib.sha256()
  for q in iter(lambda:body.read(1<<20),b''):h.update(q)
  assert h.hexdigest()==sha((src/'sparse.bin').read_bytes());rows=[dict(path='plain.txt',size=plain.size,offset_data=plain.offset_data,sha=sha(t.extractfile(plain).read())),dict(path='sparse.bin',size=sparse.size,offset_data=sparse.offset_data,sparse=sparse.sparse,sha=h.hexdigest())]
 return dict(size=p.stat().st_size,wire_sha=sha(p.read_bytes()),rows=rows)
a=produce(d/'normalized-a.tar');b=produce(d/'normalized-b.tar');assert a==b
with tempfile.TemporaryDirectory(dir=d)as tmp:
 subprocess.run(['tar','-xf',str(d/'normalized-a.tar'),'-C',tmp],check=True);assert sha(pathlib.Path(tmp,'sparse.bin').read_bytes())==a['rows'][1]['sha']
print(json.dumps(a,indent=2))
