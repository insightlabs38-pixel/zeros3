from pathlib import Path
import sys,json,zipfile,hashlib,importlib.util,random
import numpy as np, tensorstore as ts
spec=importlib.util.spec_from_file_location('ng',Path('studies/5244/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def sha(b):return hashlib.sha256(b).hexdigest()
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);base=m.source()[:,:,:41,0].astype('int64');rows=[]
 for typ in ['uint8','int8','uint16','int16','uint32','int32','uint64','int64','float32','float64']:
  a=(base*257-1000 if typ.startswith('int') else base*257).astype(typ) if not typ.startswith('float') else (base.astype(typ)/7-1)
  if typ.startswith('float'):
   a[0,0,0]=-0.;a[0,0,1]=np.inf;a[0,0,2]=-np.inf;a[0,0,3]=np.nan
  p=root/typ;p.mkdir();t=ts.open({'driver':'n5','kvstore':{'driver':'file','path':str(p)+'/'},'metadata':{'dimensions':list(a.shape),'blockSize':[3,5,11],'dataType':typ,'compression':{'type':'gzip','level':6}},'create':True,'open':False}).result();t.write(a).result();out=t.read().result();assert out.tobytes()==a.tobytes(),typ
  rng=random.Random(5258);qs=[]
  for k in range(24):
   lo=[rng.randrange(n)for n in a.shape];hi=[min(n,l+(1 if k%2==0 else 5))for n,l in zip(a.shape,lo)];s=tuple(slice(x,y)for x,y in zip(lo,hi));q=t[s].read().result();assert q.tobytes()==a[s].tobytes();qs.append(dict(lo=lo,hi=hi,sha256=sha(q.tobytes())))
  rows.append(dict(label=typ,shape=list(a.shape),whole_sha=sha(a.tobytes()),queries=qs))
 out=Path('studies/5258/out');manifest=[]
 with zipfile.ZipFile(out/'actual-types.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.rglob('*')):
   if not p.is_file()or p.name.endswith('.lock'):continue
   name=p.relative_to(root).as_posix();b=p.read_bytes();manifest.append(dict(path=name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-types.zip').read_bytes()),files=manifest),indent=2)+'\n')
 print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
