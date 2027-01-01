from pathlib import Path
import sys,json,hashlib,zipfile,random
import numpy as np,nibabel as nib
from sklearn.datasets import load_sample_image
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a)
 return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes()
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);photo=load_sample_image('flower.jpg')[:73,:89,:];fourier=np.fft.fft2(photo[:,:,0].astype('f8'))/32
 rgb=np.empty(photo.shape[:2],dtype=[('R','u1'),('G','u1'),('B','u1')])
 for j,k in enumerate(('R','G','B')):rgb[k]=photo[:,:,j]
 rgba=np.empty(photo.shape[:2],dtype=[('R','u1'),('G','u1'),('B','u1'),('A','u1')])
 for k in ('R','G','B'):rgba[k]=rgb[k]
 rgba['A']=(photo[:,:,0]//2+128).astype('u1')
 modes=[('complex64-v1-le.nii',nib.Nifti1Image,nib.Nifti1Header,'<',fourier.astype('c8'),32),('complex64-v2-be.nii.gz',nib.Nifti2Image,nib.Nifti2Header,'>',fourier.astype('c8'),32),('complex128-v2-le.nii',nib.Nifti2Image,nib.Nifti2Header,'<',fourier.astype('c16'),1792),('complex128-v1-be.nii',nib.Nifti1Image,nib.Nifti1Header,'>',fourier.astype('c16'),1792),('rgb-v1-be.nii',nib.Nifti1Image,nib.Nifti1Header,'>',rgb,128),('rgba-v2-le.nii.gz',nib.Nifti2Image,nib.Nifti2Header,'<',rgba,2304)]
 rows=[]
 for name,cls,hcls,order,a,code in modes:
  hdr=hcls(endianness=order);hdr.set_data_dtype(a.dtype);im=cls(a,np.eye(4),header=hdr)
  # Raw values must stay exact, optional complex scaling tested separately even if nontrivial.
  if code in(32,1792):im.header.set_slope_inter(.125,-2.)
  im.to_filename(root/name);x=nib.load(root/name);raw=x.dataobj.get_unscaled();req=canon(raw)==canon(a);assert req,(name,raw.dtype,a.dtype)
  rng=random.Random(5276);qs=[]
  for k in range(64):
   lo=[rng.randrange(n)for n in a.shape];hi=[min(n,l+(1 if k%2==0 else 5))for n,l in zip(a.shape,lo)];s=tuple(slice(l,h)for l,h in zip(lo,hi));v=raw[s];qs.append(dict(lo=lo,hi=hi,raw_sha=sha(canon(v))))
  rows.append(dict(label=name,shape=list(a.shape),dtype=str(raw.dtype),version=2 if isinstance(x.header,nib.Nifti2Header)else 1,code=int(x.header['datatype']),bitpix=int(x.header['bitpix']),endianness=x.header.endianness,raw_sha=sha(canon(raw)),slope=float(x.dataobj.slope),inter=float(x.dataobj.inter),queries=qs))
 out=Path('studies/5276/out');entries=[]
 with zipfile.ZipFile(out/'actual-compound-nifti.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.iterdir()):
   b=p.read_bytes();entries.append(dict(path=p.name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(p.name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-compound-nifti.zip').read_bytes()),files=entries),indent=2)+'\n');print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
