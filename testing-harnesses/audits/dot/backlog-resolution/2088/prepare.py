import collections,hashlib,io,json,pathlib,tarfile
d=pathlib.Path(__file__).parent
prefix=d/'source-prefix.tar'
assert hashlib.sha256(prefix.read_bytes()).hexdigest()=='132e8c5ef3638303f1c2b0745b8b4f09d0c7ccd16d648e62feaeeeed794f6d6f'
groups=[]; cur=[]; key=None
try:
 with tarfile.open(prefix,'r:') as tf:
  for h in tf:
   if not h.isreg():continue
   p=pathlib.PurePosixPath(h.name); k=str(p.parent / p.name.split('.',1)[0])
   if key is not None and key!=k:
    groups.append(cur);cur=[]
   key=k
   v=tf.extractfile(h).read()
   if len(v)!=h.size:break
   cur.append((h.name,v))
except (tarfile.ReadError,EOFError,OSError):pass
# Final incomplete group is omitted even if its last record happened to fit.
groups=[g for g in groups if len(g)==2 and {n.rsplit('.',1)[1] for n,v in g}=={'json','png'}]
assert len(groups)>4
def digest(g):
 h=hashlib.sha256(b'zeros3-sample 1\n')
 for name,v in sorted(g,key=lambda x:x[0].rsplit('.',1)[1]):
  h.update((name.rsplit('.',1)[1]+'\n'+str(len(v))+'\n').encode());h.update(v)
 return h.hexdigest()
for reverse in [False,True]:
 p=d/('real-reordered.tar' if reverse else 'real.tar')
 with tarfile.open(p,'w',format=tarfile.USTAR_FORMAT) as t:
  for g in groups:
   for name,v in sorted(g,key=lambda x:x[0],reverse=reverse):
    h=tarfile.TarInfo(name);h.size=len(v);h.mode=0o644;t.addfile(h,io.BytesIO(v))
manifest={'source':'https://storage.googleapis.com/webdataset/testdata/publaynet-train-000000.tar','source_prefix_bytes':prefix.stat().st_size,'source_prefix_sha256':hashlib.sha256(prefix.read_bytes()).hexdigest(),'samples':len(groups),'ids':[digest(g) for g in groups],'fixtures':{p.name:{'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()} for p in (d/'real.tar',d/'real-reordered.tar')}}
(d/'fixture.json').write_text(json.dumps(manifest,indent=2)+'\n')
print(json.dumps({k:v for k,v in manifest.items() if k!='ids'},indent=2))
