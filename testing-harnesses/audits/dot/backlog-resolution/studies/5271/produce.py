from pathlib import Path
import sys,json,zipfile,hashlib,random,importlib.util
import numpy as np,nibabel as nib
from nibabel.cifti2 import cifti2_axes as ax
spec=importlib.util.spec_from_file_location('p',Path('studies/5269/produce.py'));mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);old=Path('/tmp/zs-cifti5269-restored');modes={'source.dconn.nii':'ConnDense','source.dscalar.nii':'ConnDenseScalar','source.dlabel.nii':'ConnDenseLabel','source.dtseries.nii':'ConnDenseSeries','source.pconn.nii':'ConnParcels'}
 for name,intent in modes.items():
  im=nib.load(old/name);a=im.dataobj.get_unscaled();axes=[im.header.get_axis(i)for i in range(len(im.shape))]
  if name.endswith('dscalar.nii'):axes[0]=ax.ScalarAxis(['μ & mean','σ² <variance>'],meta=[{'source':'α & β'},{'source':'<fixture>'}])
  if name.endswith('dlabel.nii'):axes[0]=ax.LabelAxis(['λ & labels'],[{0:('低 & low',(0.,0.,0.,1.)),1:('高 <high>',(1.,0.,0.,1.))}],meta=[{'type':'λ < & >'}])
  h=nib.Cifti2Header.from_axes(axes)
  if name.endswith('dtseries.nii'):
   m=h.matrix.get_index_map(0);m.series_exponent=-3;m.series_start=250;m.series_step=1500
  o=nib.Cifti2Image(a,header=h);o.nifti_header.set_data_dtype(a.dtype);o.nifti_header.set_intent(intent);o.to_filename(root/name)
 im=nib.load(old/'source.dtseries.nii');a=im.dataobj.get_unscaled();h=nib.Cifti2Header.from_axes([ax.ScalarAxis(['actual','actual+1']),im.header.get_axis(0),im.header.get_axis(1)]);b=np.stack([a,a+1]).astype('f4');x=nib.Cifti2Image(b,header=h);x.nifti_header.set_data_dtype(b.dtype);x.nifti_header.set_intent('ConnUnknown');x.to_filename(root/'source-3axis.nii')
 rows=[]
 for p in sorted(root.iterdir()):
  x=nib.load(p);a=x.dataobj.get_unscaled();actual=np.asarray(x.dataobj);axes=[mod.describe(x.header.get_axis(i))for i in range(len(x.shape))];rng=random.Random(5271);qs=[]
  for k in range(32):
   lo=[rng.randrange(n)for n in x.shape];hi=[min(n,l+(1 if k%2==0 else 5))for n,l in zip(x.shape,lo)];sl=tuple(slice(l,h)for l,h in zip(lo,hi));v=np.asarray(x.dataobj[sl]);assert np.array_equal(v,actual[sl]);qs.append(dict(lo=lo,hi=hi,raw_sha=mod.sha(mod.canon(a[sl])),scaled_sha=mod.sha(mod.canon(v))))
  intent=int(x.nifti_header['intent_code']);assert intent==int(nib.nifti1.intent_codes.code[modes[p.name]])if p.name in modes else intent==3000
  rows.append(dict(label=p.name,shape=x.shape,dtype=a.dtype.str,offset=int(x.dataobj.offset),slope=float(x.dataobj.slope),inter=float(x.dataobj.inter),raw_sha=mod.sha(mod.canon(a)),scaled_sha=mod.sha(mod.canon(actual)),axes=axes,queries=qs,intent=intent))
 out=Path('studies/5271/out');entries=[]
 with zipfile.ZipFile(out/'actual-cifti-intents.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9)as z:
  for p in sorted(root.iterdir()):
   b=p.read_bytes();entries.append(dict(path=p.name,bytes=len(b),sha256=mod.sha(b)));i=zipfile.ZipInfo(p.name,date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=mod.sha((out/'actual-cifti-intents.zip').read_bytes()),files=entries),indent=2)+'\n');print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
