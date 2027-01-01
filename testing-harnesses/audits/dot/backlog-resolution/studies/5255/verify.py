from pathlib import Path
import sys,hashlib,json,random,itertools,zipfile,importlib.util
import numpy as np,tensorstore as ts
sys.path.insert(0,str(Path('studies/5254').resolve()))
from read import DB,source,sha
def main():
 root=Path(sys.argv[1]);expected=source();ret=[]
 for kind in ('raw','gzip'):
  p=root/kind/'data';db=DB(p);t=ts.open({'driver':'n5','kvstore':{'driver':'file','path':str(p)+'/'}}).result();actual=t.read().result();assert np.array_equal(actual,expected)
  whole=np.zeros(db.shape,dtype='<u2');missing=clipped=padded=0
  for g in itertools.product(*(range(n)for n in db.grid)):
   b,dims,size,hidden=db.read(g);st=tuple(g[i]*db.block[i]for i in range(db.rank));sl=tuple(slice(st[i],st[i]+b.shape[i])for i in range(db.rank));assert np.array_equal(b,expected[sl]);whole[sl]=b;assert hidden==0
   if dims is None:missing+=1
   elif dims!=b.shape:padded+=1
   elif dims!=db.block:clipped+=1
  assert np.array_equal(whole,expected) and clipped==234 and padded==0 and missing==1
  rr=random.Random(5255);qs=[]
  for k in range(48):
   lo=[rr.randrange(db.shape[i])for i in range(db.rank)];span=(1,1,1,1)if k%2==0 else(4,3,41,2);hi=[min(db.shape[i],lo[i]+span[i])for i in range(db.rank)]
   b,bytes_,n=db.query(lo,hi);sl=tuple(slice(lo[i],hi[i])for i in range(db.rank));assert np.array_equal(b,expected[sl])and np.array_equal(b,t[sl].read().result());qs.append(dict(lo=lo,hi=hi,sha256=sha(b.tobytes()),bytes=bytes_,chunks=n))
  phys=[f for f in (root/kind).rglob('*')if f.is_file()and not f.name.endswith('.lock')]
  ret.append(dict(kind=kind,physical_files=len(phys),physical_bytes=sum(f.stat().st_size for f in phys),logical_sha=sha(whole.tobytes()),physical_chunks=len(db.paths),clipped=clipped,padded=padded,missing=missing,queries=qs,exact=True))
 print(json.dumps(ret,indent=2,sort_keys=True))
 if len(sys.argv)>2 and sys.argv[2]=='--archive':
  out=Path('studies/5255/out');entries=[]
  with zipfile.ZipFile(out/'actual-java-n5.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
   for p in sorted(root.rglob('*')):
    if p.is_file()and not p.name.endswith('.lock'):
     name=p.relative_to(root).as_posix();b=p.read_bytes();entries.append(dict(path=name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
  (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-java-n5.zip').read_bytes()),files=entries),indent=2)+'\n')
if __name__=='__main__':main()
