from pathlib import Path
import os,sys,json,hashlib,zipfile,random
from sklearn.datasets import load_sample_image
import tensorstore as ts
def sha(b):return hashlib.sha256(b).hexdigest()
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);rows=[]
 for name in ['china.jpg','flower.jpg']:
  a=load_sample_image(name)
  for side in (64,128,256):
   key=f'{name[:-4]}-{side}';p=root/key;p.mkdir();t=ts.open({'driver':'n5','kvstore':{'driver':'file','path':str(p)+'/'},'metadata':{'dimensions':list(a.shape),'blockSize':[side,side,3],'dataType':'uint8','compression':{'type':'raw'}},'create':True,'open':False}).result();t.write(a).result();assert t.read().result().tobytes()==a.tobytes()
   rng=random.Random(5261);qs=[]
   for k in range(96):
    lo=[rng.randrange(n)for n in a.shape];span=[(1,1,1),(8,8,3),(32,32,3),(64,4,3)][k%4];hi=[min(n,x+y)for n,x,y in zip(a.shape,lo,span)];s=tuple(slice(x,y)for x,y in zip(lo,hi));b=t[s].read().result();assert b.tobytes()==a[s].tobytes();qs.append(dict(lo=lo,hi=hi,sha256=sha(b.tobytes())))
   rows.append(dict(label=key,shape=list(a.shape),whole_sha=sha(a.tobytes()),queries=qs))
 out=Path('studies/5261/out');entries=[]
 with zipfile.ZipFile(out/'actual-images.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.rglob('*')):
   if not p.is_file()or p.name.endswith('.lock'):continue
   name=p.relative_to(root).as_posix();b=p.read_bytes();entries.append(dict(path=name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-images.zip').read_bytes()),files=entries),indent=2)+'\n')
 print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
