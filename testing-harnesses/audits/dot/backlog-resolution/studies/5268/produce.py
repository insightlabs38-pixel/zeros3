from pathlib import Path
import os,sys,json,hashlib,struct
import numpy as np,nibabel as nib
from sklearn.datasets import load_sample_image
def sha(b):return hashlib.sha256(b).hexdigest()
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);out=Path('studies/5268/out');source=load_sample_image('flower.jpg').reshape(-1);rows=[]
 for name,shape,offset,points in [
  ('wide-dims.nii',(65537,32768),544,[(0,0),(1,2),(32768,16384),(65536,32767),(54321,31)]),
  ('wide-offset.nii',(17,19,23),2**32+544,[(0,0,0),(1,2,3),(8,9,11),(16,18,22),(7,8,9)])]:
  hdr=nib.Nifti2Header();hdr.set_data_shape(shape);hdr.set_data_dtype(np.uint8);hdr.set_data_offset(offset);hdr.set_slope_inter(1,0);header=root/name
  # Serialize an actual official header, then allocate logical zeros sparsely and write selected bytes.
  with header.open('wb')as f:hdr.write_to(f);assert f.tell()==544;f.truncate(offset+int(np.prod(shape,dtype=np.int64)));writes=[]
  with header.open('r+b',buffering=0)as f:
   for i,p in enumerate(points):
    index=sum(p[j]*int(np.prod(shape[:j],dtype=np.int64))for j in range(len(shape)));v=int(source[100+i*19]);assert v!=0;f.seek(offset+index);f.write(bytes([v]));writes.append(dict(pos=p,offset=offset+index,value=v))
  im=nib.load(header);assert im.shape==shape and im.dataobj.offset==offset
  queries=[]
  for p in points+[tuple(0 for _ in shape),tuple(2 for _ in shape),tuple(n-2 for n in shape)]:
   v=int(im.dataobj[p]);expected=next((x['value']for x in writes if tuple(x['pos'])==tuple(p)),0);assert v==expected;queries.append(dict(pos=p,value=v))
  raw=header.open('rb').read(544);(out/(name+'.header')).write_bytes(raw);st=header.stat();rows.append(dict(label=name,shape=shape,offset=offset,logical_file_bytes=st.st_size,allocated_bytes=st.st_blocks*512,header_sha=sha(raw),writes=writes,queries=queries))
 print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
