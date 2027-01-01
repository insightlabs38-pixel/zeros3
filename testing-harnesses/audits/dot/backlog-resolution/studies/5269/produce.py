from pathlib import Path
import sys,shutil,json,zipfile,hashlib,random
import numpy as np,nibabel as nib
from nibabel.cifti2 import cifti2_axes as ax
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a);return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes()
def describe(a):
 d=dict(type=type(a).__name__,size=len(a))
 if isinstance(a,ax.BrainModelAxis):d.update(names=a.name.tolist(),voxel=a.voxel.tolist(),vertex=a.vertex.tolist(),nvertices={k:int(v)for k,v in a.nvertices.items()},volume_shape=list(a.volume_shape)if a.volume_shape else None,affine=a.affine.tolist()if a.affine is not None else None)
 elif isinstance(a,ax.ParcelsAxis):d.update(names=a.name.tolist(),voxels=[v.tolist()for v in a.voxels],vertices=[{k:v.tolist()for k,v in x.items()}for x in a.vertices],nvertices={k:int(v)for k,v in a.nvertices.items()},volume_shape=list(a.volume_shape)if a.volume_shape else None,affine=a.affine.tolist()if a.affine is not None else None)
 elif isinstance(a,ax.SeriesAxis):d.update(start=float(a.start),step=float(a.step),unit=a.unit)
 elif isinstance(a,ax.ScalarAxis):d.update(names=a.name.tolist(),meta=[dict(x)for x in a.meta])
 elif isinstance(a,ax.LabelAxis):d.update(names=a.name.tolist(),meta=[dict(x)for x in a.meta],labels=[{str(k):[v[0],list(v[1])]for k,v in x.items()}for x in a.label])
 else:raise ValueError(type(a))
 return d
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);path=Path(nib.__file__).parent/'tests/data';shutil.copyfile(path/'row_major.dconn.nii',root/'row_major.dconn.nii')
 im=nib.load(path/'functional.nii');a=im.dataobj.get_unscaled();mask=np.zeros(a.shape[:3],bool)
 for k,p in enumerate(np.argwhere(a[:,:,:,0]!=0)[::11][:64]):mask[tuple(p)]=True
 vox=ax.BrainModelAxis.from_mask(mask,name='ThalamusLeft',affine=im.affine);surf=ax.BrainModelAxis.from_surface(np.array([0,3,7,12]),16,name='CortexRight');brain=vox+surf
 actual=a[mask,:].T.astype('f4');values=np.concatenate((actual,actual[:,:4]),axis=1)
 assert values.shape==(20,len(brain))
 series=ax.SeriesAxis(0.25,1.5,len(values),unit='SECOND');scalar=ax.ScalarAxis(['mean','variance'],meta=[{'source':'public fixture'},{'source':'public fixture'}]);label=ax.LabelAxis(['source-threshold'],[{0:('low',(0.,0.,0.,1.)),1:('high',(1.,0.,0.,1.))}],meta=[{'method':'controlled threshold'}])
 split=len(brain)//2;parcels=ax.ParcelsAxis.from_brain_models([('first',brain[:split]),('second',brain[split:])]);center=(values-values.mean(axis=0))
 variants=[('source.dtseries.nii',(series,brain),values),('source.dscalar.nii',(scalar,brain),np.stack([values.mean(0),values.var(0)]).astype('f4')),('source.dlabel.nii',(label,brain),(values[:1,:]>np.median(values)).astype('i2')),('source.dconn.nii',(brain,brain),(center.T@center).astype('f4')),('source.pconn.nii',(parcels,parcels),np.array([[np.sum(center[:,:split]**2),np.sum(center[:,:split])*np.sum(center[:,split:])],[np.sum(center[:,:split])*np.sum(center[:,split:]),np.sum(center[:,split:]**2)]],dtype='f4'))]
 for name,axes,data in variants:
  h=nib.Cifti2Header.from_axes(axes);img=nib.Cifti2Image(data,header=h);img.nifti_header.set_data_dtype(data.dtype);img.to_filename(root/name)
 rows=[]
 for p in sorted(root.iterdir()):
  x=nib.load(p);a=x.dataobj.get_unscaled();actual=np.asarray(x.dataobj);assert a.shape==x.shape;axes=[describe(x.header.get_axis(i))for i in range(len(x.shape))];rng=random.Random(5269);qs=[]
  for k in range(32):
   lo=[rng.randrange(n)for n in x.shape];hi=[min(n,l+(1 if k%2==0 else 5))for n,l in zip(x.shape,lo)];sl=tuple(slice(l,h)for l,h in zip(lo,hi));q=np.asarray(x.dataobj[sl]);assert np.array_equal(q,actual[sl]);qs.append(dict(lo=lo,hi=hi,raw_sha=sha(canon(a[sl])),scaled_sha=sha(canon(q))))
  rows.append(dict(label=p.name,shape=x.shape,dtype=a.dtype.str,offset=int(x.dataobj.offset),slope=float(x.dataobj.slope),inter=float(x.dataobj.inter),raw_sha=sha(canon(a)),scaled_sha=sha(canon(actual)),axes=axes,queries=qs))
 out=Path('studies/5269/out');entries=[]
 with zipfile.ZipFile(out/'actual-cifti.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.iterdir()):
   b=p.read_bytes();entries.append(dict(path=p.name,bytes=len(b),sha256=sha(b)));i=zipfile.ZipInfo(p.name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-cifti.zip').read_bytes()),files=entries),indent=2)+'\n');print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
