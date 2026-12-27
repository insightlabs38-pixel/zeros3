from pathlib import Path
import hashlib,json,shutil,time
import numpy as np,zarr
d=Path('/tmp/zs-resume/studies/2142');orig=Path('/tmp/zs-resume/studies/2110/v2')
def digest(x):
 a=np.asarray(x)
 return hashlib.sha256(a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes(order='C')).hexdigest()
def files(path):
 return {str(p.relative_to(path)):hashlib.sha256(p.read_bytes()).hexdigest() for p in path.rglob('*') if p.is_file()}
def changed(a,b):
 return sorted(k for k in a.keys()|b.keys() if a.get(k)!=b.get(k))
out=[]
for name in ('gzip-f','raw-c','sparse'):
 source=orig/name
 old=zarr.open_array(str(source),mode='r')[...]
 oldShape=old.shape;shrink=(33,18,40);grow=(65,25,53)
 for mode in ('ordinary-external','cleared-edge'):
  path=d/(name+'-'+mode)
  if path.exists():shutil.rmtree(path)
  shutil.copytree(source,path)
  a=zarr.open_array(str(path),mode='r+');before=files(path)
  # Native layout contract: removed logical elements become fill before later expansion.
  if mode=='cleared-edge':
   a[shrink[0]:,:,:]=a.fill_value
   a[:shrink[0],shrink[1]:,:]=a.fill_value
   a[:shrink[0],:shrink[1],shrink[2]:]=a.fill_value
  clear=files(path)
  a.resize(shrink);small=np.asarray(a[...]);afterShrink=files(path);assert np.array_equal(small,old[:33,:18,:40])
  a.resize(grow);large=np.asarray(a[...]);afterGrow=files(path)
  expect=np.full(grow,a.fill_value,dtype=a.dtype);expect[:33,:18,:40]=old[:33,:18,:40]
  diff=np.count_nonzero(large!=expect)
  if mode=='cleared-edge':assert diff==0
  print(json.dumps(dict(name=name,mode=mode,shape=oldShape,chunks=a.chunks,small_sha=digest(small),regrown_sha=digest(large),strict_expected_sha=digest(expect),outside_nonfill=int(diff),clear_changed=len(changed(before,clear)),resize_changed=len(changed(clear,afterShrink)),regrow_changed=len(changed(afterShrink,afterGrow)),old_files=len(before),shrink_files=len(afterShrink),grow_files=len(afterGrow))),flush=True)
  out.append(dict(name=name,mode=mode,original=digest(old),shrunk=digest(small),regrown=digest(large),strict_expected=digest(expect),changed_clear=changed(before,clear),changed_shrink=changed(clear,afterShrink),changed_grow=changed(afterShrink,afterGrow),outside_nonfill=int(diff),fill=float(a.fill_value)))
(d/'results.json').write_text(json.dumps(out,indent=2))
