"""Independent actual complex source typed identity oracle."""
import hashlib,io,json,pathlib,struct,sys
import numpy as np,scipy.io as sio
root=pathlib.Path(sys.argv[1])
for p in sorted(root.glob('*.source.mtx')):
 raw=p.read_bytes();a=sio.mmread(io.BytesIO(raw)).tocoo();idx=np.lexsort((a.col,a.row))
 for width in (4,8):
  values=np.ascontiguousarray(a.data[idx],dtype='<c'+str(2*width)).view('<u'+str(width)).reshape(-1,2)
  h=hashlib.sha256(b'ZeroS3 sparse complex bits v1\0'+struct.pack('<QQQ',*a.shape,width))
  for r,c,(re,im) in zip(a.row[idx],a.col[idx],values):h.update(struct.pack('<QQQQ',int(r),int(c),int(re),int(im)))
  print(json.dumps(dict(file=p.name,width=width,rows=a.shape[0],dimensions=a.shape[1],entries=len(values),sourceSHA=h.hexdigest(),wireSHA=hashlib.sha256(raw).hexdigest()),sort_keys=True))
