from pathlib import Path
import sys,json,hashlib,zipfile,gzip,random
import numpy as np,nibabel as nib,pysam
from sklearn.datasets import load_sample_image
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a);return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes()
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);src=Path('/tmp/zs-nifti5265-restored');inputs={}
 for name in ['example4d.nii.gz','example_nifti2.nii.gz','anatomical.nii','functional.nii']:
  p=src/name;b=gzip.decompress(p.read_bytes())if name.endswith('.gz')else p.read_bytes();inputs[name.removesuffix('.gz')]=(b,len(p.read_bytes())if name.endswith('.gz')else len(gzip.compress(b,compresslevel=6,mtime=0)))
 a=np.stack([load_sample_image(x)for x in ('china.jpg','flower.jpg')],axis=-1);h=nib.Nifti2Image(a,np.eye(4));h.header.set_data_dtype(np.uint8);p=root/'full-photos.nii';h.to_filename(p);b=p.read_bytes();p.unlink();inputs['full-photos.nii']=(b,len(gzip.compress(b,compresslevel=6,mtime=0)))
 rows=[]
 for name,(plain,gzsize) in inputs.items():
  raw=root/name;raw.write_bytes(plain);dest=root/(name+'.gz');pysam.tabix_compress(str(raw),str(dest),force=True);raw.unlink()
  wire=dest.read_bytes();assert gzip.decompress(wire)==plain
  im=nib.load(dest);proxy=im.dataobj;a=proxy.get_unscaled();rng=random.Random(5272);qs=[]
  for k in range(64):
   lo=[rng.randrange(n)for n in a.shape];hi=[min(n,l+(1 if k%2==0 else (6 if i==0 else 3)))for i,(l,n)in enumerate(zip(lo,a.shape))];sl=tuple(slice(l,h)for l,h in zip(lo,hi));v=np.asarray(proxy[sl]);qs.append(dict(lo=lo,hi=hi,raw_sha=sha(canon(a[sl])),scaled_value_sha=sha(canon(v))))
  rows.append(dict(label=dest.name,shape=a.shape,dtype=a.dtype.str,offset=int(proxy.offset),slope=float(proxy.slope),inter=float(proxy.inter),raw_sha=sha(canon(a)),plain_sha=sha(plain),plain_bytes=len(plain),ordinary_gzip_bytes=gzsize,bgzf_bytes=len(wire),bgzf_sha=sha(wire),queries=qs))
 out=Path('studies/5272/out');entries=[]
 with zipfile.ZipFile(out/'actual-bgzf-nifti.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.iterdir()):
   b=p.read_bytes();entries.append(dict(path=p.name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(p.name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-bgzf-nifti.zip').read_bytes()),files=entries),indent=2)+'\n');print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
