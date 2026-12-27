from pathlib import Path
import shutil,json,hashlib
import numpy as np,zarr,numcodecs
base=Path('/tmp/zs-resume/studies')
d=base/'2162';root=d/'actual';orig=base/'2110/v2'
if root.exists():shutil.rmtree(root)
g=zarr.open_group(str(root),mode='w',zarr_format=2);g.create_group('nested')
for n,k in [('gzip-f','nested/gzip-f'),('raw-c','raw-c'),('sparse','sparse'),('half','keep')]:shutil.copytree(orig/n,root/k)
# Actual ordinary external shrink retains hidden boundary elements; consolidate at the new shape.
shutil.copytree(orig/'raw-c',root/'external-clipped')
a=zarr.open_array(str(root/'external-clipped'),mode='r+');a.resize((33,18,40))
# Huge sparse actual v2 array from the same real weather values as prior2143 source.
h=g.create_array('huge',shape=(1<<25,1<<10),chunks=(32,32),dtype='<i2',fill_value=-999,compressor=numcodecs.GZip(level=1))
source=zarr.open_array(str(orig/'raw-c'),mode='r')[...].reshape(-1)
pts=[(0,0),((1<<24)-8,500),((1<<25)-8,1000)]
for i,(x,y) in enumerate(pts):h[x:x+4,y:y+4]=source[i*16:(i+1)*16].reshape(4,4)
zarr.consolidate_metadata(str(root/'nested'));zarr.consolidate_metadata(str(root))
def dg(a):
 a=np.asarray(a);return hashlib.sha256(a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes(order='C')).hexdigest()
result={}
for n in ('nested/gzip-f','raw-c','sparse','external-clipped','keep'):
 a=zarr.open_array(str(root/n),mode='r');old=np.asarray(a[...]);result[n]=dict(old_sha=dg(old),shape=list(old.shape),fill=float(a.fill_value))
 if n=='keep':continue
 small=(33,18,40);big=(65,25,53);cut=old[:33,:18,:40];restored=np.full(big,a.fill_value,dtype=old.dtype);restored[:33,:18,:40]=cut
 result[n].update(shrink_sha=dg(cut),grown_sha=dg(restored),shrink=list(small),grow=list(big))
# Actual sparse selected value oracle after shrink and regrow. Former out-of-grid far point must stay fill.
q={}
for phase,shape in [('old',(1<<25,1<<10)),('shrink',(1<<24,1<<9)),('grow',(1<<25,1<<10))]:
 sel=[]
 for i,(x,y) in enumerate(pts):
  if x+4>shape[0] or y+4>shape[1]:continue
  expect=source[i*16:(i+1)*16].reshape(4,4) if phase=='old' or i<2 else np.full((4,4),-999,dtype='<i2')
  sel.append(dict(region=f'{x}:{x+4},{y}:{y+4}',sha256=dg(expect)))
 q[phase]=sel
result['huge']=dict(shape=[1<<25,1<<10],shrink=[1<<24,1<<9],grow=[1<<25,1<<10],regions=q)
files={str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in root.rglob('*') if p.is_file()}
(d/'fixture.json').write_text(json.dumps(dict(arrays=result,files=files),indent=2));print('actual v2 file count',len(files));print(json.dumps(result,indent=2))
