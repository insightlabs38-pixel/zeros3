from pathlib import Path
import sys,json,hashlib,zipfile,random,importlib.util
import numpy as np,nibabel as nib
spec=importlib.util.spec_from_file_location('p',Path('studies/5269/produce.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);src=Path('/tmp/zs-cifti5269-restored/source.dtseries.nii');a=nib.load(src);raw=a.dataobj.get_unscaled().astype('i2');h=nib.Cifti2Header.from_axes([a.header.get_axis(i)for i in range(len(a.shape))]);im=nib.Cifti2Image(raw,header=h);im.nifti_header.set_data_dtype(np.int16);im.nifti_header.set_intent('ConnDenseSeries');im.nifti_header.set_slope_inter(.25,2.5);p=root/'scaled.dtseries.nii';im.to_filename(p);x=nib.load(p);n2=nib.Nifti2Image(raw.reshape((1,1,1,1)+raw.shape),None,header=x.nifti_header.copy());n2.header.set_slope_inter(.25,2.5);n2.to_filename(p);x=nib.load(p);raw2=x.dataobj.get_unscaled();scaled=np.asarray(x.dataobj,dtype=np.float64);assert raw2.tobytes()==raw.tobytes()and np.array_equal(scaled,raw.astype('f8')*.25+2.5)
 rng=random.Random(5279);qs=[]
 for k in range(64):
  lo=[rng.randrange(n)for n in x.shape];hi=[min(n,l+(1 if k%2==0 else 5))for n,l in zip(x.shape,lo)];sl=tuple(slice(l,h)for l,h in zip(lo,hi));qs.append(dict(lo=lo,hi=hi,raw_sha=m.sha(m.canon(raw[sl])),scaled_sha=m.sha(m.canon(scaled[sl]))))
 r=dict(label=p.name,shape=x.shape,dtype=raw2.dtype.str,offset=int(x.dataobj.offset),slope=float(x.dataobj.slope),inter=float(x.dataobj.inter),raw_sha=m.sha(m.canon(raw)),scaled_sha=m.sha(m.canon(scaled)),axes=[m.describe(x.header.get_axis(i))for i in range(len(x.shape))],queries=qs)
 out=Path('studies/5279/out');b=p.read_bytes();(out/p.name).write_bytes(b);(out/'scaled-fixture.json').write_text(json.dumps(dict(path=p.name,bytes=len(b),sha256=m.sha(b)),indent=2)+'\n')
 print(json.dumps(r,indent=2,sort_keys=True))
if __name__=='__main__':main()
