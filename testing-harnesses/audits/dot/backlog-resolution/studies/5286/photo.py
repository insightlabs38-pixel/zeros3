from pathlib import Path
import sys,json,hashlib,gzip,zipfile
import numpy as np,nibabel as nib
def sha(b):return hashlib.sha256(b).hexdigest()
root=Path(sys.argv[1]);root.mkdir(exist_ok=False);source=Path('/tmp/zs-bgzf-nifti5272-restored/full-photos.nii.gz');raw=gzip.decompress(source.read_bytes());p=root/'photo-r0.nii';p.write_bytes(raw);x=nib.load(p);a=x.dataobj.get_unscaled();rows=[]
for rev in (1,2):
 h=x.header.copy();h.extensions.append(nib.nifti1.Nifti1Extension(6,b'controlled scientific metadata offset revision one and native selection holds'))
 v=a.copy()
 if rev==2:
  h.extensions.append(nib.nifti1.Nifti1Extension(6,b'revision two retains all but a localized actual tile, byte order unchanged'));v[100:132,180:212,0,1]=(v[100:132,180:212,0,1].astype('u2')+7).astype('u1')
 im=nib.Nifti2Image(v,x.affine,header=h);im.header.set_data_dtype(np.uint8);p=root/f'photo-r{rev}.nii';im.to_filename(p);actual=nib.load(p);assert np.array_equal(actual.dataobj.get_unscaled(),v)
for p in sorted(root.iterdir()):
 b=p.read_bytes();x=nib.load(p);rows.append(dict(label=p.name,bytes=len(b),sha256=sha(b),offset=int(x.dataobj.offset),voxel_sha=sha(x.dataobj.get_unscaled().tobytes())))
out=Path('studies/5286/out')
with zipfile.ZipFile(out/'photo-revisions.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
 for p in sorted(root.iterdir()):
  i=zipfile.ZipInfo(p.name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,p.read_bytes())
(out/'photo-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'photo-revisions.zip').read_bytes()),files=rows),indent=2)+'\n');print(json.dumps(rows,indent=2))
