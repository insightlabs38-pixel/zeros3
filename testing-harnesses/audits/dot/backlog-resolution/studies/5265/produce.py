from pathlib import Path
import sys,shutil,json,zipfile,hashlib,random
import numpy as np,nibabel as nib
from sklearn.datasets import load_sample_image
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a);return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes(order='C')
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);data=Path(nib.__file__).parent/'tests/data';original=['anatomical.nii','example4d.nii.gz','example_nifti2.nii.gz','functional.nii','reoriented_anat_moved.nii','resampled_anat_moved.nii','standard.nii.gz']
 for name in original:shutil.copyfile(data/name,root/name)
 # Real public sample image pixels, varied ordinary NIfTI storage versions and byte order.
 photo=load_sample_image('china.jpg')[:65,:79,:].astype(np.int16)-120
 affine=np.array([[0,-2,0,13],[3,0,0,-17],[0,0,-4,31],[0,0,0,1]],dtype=float);alternate=np.array([[2,0,0,-11],[0,3,0,23],[0,0,4,7],[0,0,0,1]],dtype=float)
 names=original[:]
 specs=[('producer-v1-be.nii',nib.Nifti1Image,nib.Nifti1Header,'>'),('producer-v1-pair.hdr',nib.Nifti1Pair,nib.Nifti1Header,'<'),('producer-v2-be.nii',nib.Nifti2Image,nib.Nifti2Header,'>'),('producer-v2-pair.hdr',nib.Nifti2Pair,nib.Nifti2Header,'<'),('producer-v2-gzip.nii.gz',nib.Nifti2Image,nib.Nifti2Header,'<'),('producer-v1-pair-gzip.hdr.gz',nib.Nifti1Pair,nib.Nifti1Header,'>')]
 for name,cls,hcls,order in specs:
  hdr=hcls(endianness=order);hdr.set_data_dtype(np.int16);im=cls(photo,affine,header=hdr);im.set_qform(affine,code=1);im.set_sform(alternate,code=2);im.header.set_slope_inter(0.125,-3.5);im.header.extensions.append(nib.nifti1.Nifti1Extension(6,b'ZeroS3 public image storage reference'));im.to_filename(root/name);names.append(name)
 rows=[]
 for name in names:
  im=nib.load(root/name);h=im.header;proxy=im.dataobj;raw=proxy.get_unscaled();scaled=np.asarray(proxy,dtype=np.float64);rng=random.Random(5265);qs=[]
  for k in range(32):
   lo=[rng.randrange(n)for n in im.shape];hi=[min(n,a+(1 if k%2==0 else (6 if j==0 else 3)))for j,(a,n)in enumerate(zip(lo,im.shape))];sl=tuple(slice(a,b)for a,b in zip(lo,hi));v=np.asarray(proxy[sl],dtype=np.float64);assert np.array_equal(v,scaled[sl],equal_nan=True);qs.append(dict(lo=lo,hi=hi,raw_sha=sha(canon(raw[sl])),scaled_sha=sha(canon(v))))
  q,qc=h.get_qform(coded=True);s,sc=h.get_sform(coded=True)
  rows.append(dict(label=name,shape=list(im.shape),dtype=raw.dtype.str,version=2 if isinstance(h,nib.Nifti2Header)else 1,offset=int(proxy.offset),slope=float(proxy.slope),inter=float(proxy.inter),qform_code=int(qc),sform_code=int(sc),qform=q.tolist()if q is not None else None,sform=s.tolist()if s is not None else None,affine=im.affine.tolist(),extensions=[dict(code=int(e.get_code()),size=int(e.get_sizeondisk()))for e in h.extensions],raw_sha=sha(canon(raw)),scaled_sha=sha(canon(scaled)),queries=qs))
 out=Path('studies/5265/out');entries=[]
 with zipfile.ZipFile(out/'actual-nifti.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.iterdir()):
   b=p.read_bytes();entries.append(dict(path=p.name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(p.name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-nifti.zip').read_bytes()),files=entries),indent=2)+'\n')
 print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
