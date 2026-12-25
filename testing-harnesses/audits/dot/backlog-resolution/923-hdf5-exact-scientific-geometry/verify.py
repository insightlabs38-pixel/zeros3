#!/usr/bin/env python3
"""Independent built-in deflate/shuffle projection of verified healthy HDF5 physical chunks."""
from pathlib import Path
import json,hashlib,zlib,numpy as np,math,collections
p=Path(__file__).resolve().parent;corpus=p.parent/'stem918-corpus'
rows=json.loads((p/'geometry.json').read_text())
for row in rows:
 assert row['layout']==2 and all(f['code'] in (1,2) for f in row['filters'])
 raw=(corpus/row['source']).read_bytes();shape=tuple(row['shape']);cs=tuple(row['chunk_shape']);w=row['itemsize']
 target=np.zeros(shape+(w,),dtype=np.uint8);coverage=np.zeros(shape,dtype=np.bool_)
 frames=collections.Counter();stored={}
 for chunk in row['chunks']:
  off,n,mask=chunk['offset'],chunk['bytes'],chunk['mask'];assert off+n<=len(raw) and mask==0
  compressed=raw[off:off+n];assert hashlib.sha256(compressed).hexdigest()==chunk['sha256']
  expected=math.prod(cs)*w;z=zlib.decompressobj();data=z.decompress(compressed,expected+1);assert z.eof and not z.unconsumed_tail and not z.unused_data and len(data)==expected
  if any(f['code']==2 for f in row['filters']):
   data=np.frombuffer(data,dtype=np.uint8).reshape(w,-1).T.copy().tobytes()
  assert len(data)==expected
  a=np.frombuffer(data,dtype=np.uint8).reshape(cs+(w,))
  lo=tuple(chunk['coord']);hi=tuple(min(a+b,d) for a,b,d in zip(lo,cs,shape))
  dest=tuple(slice(a,b) for a,b in zip(lo,hi));src=tuple(slice(0,b-a) for a,b in zip(lo,hi))
  assert not coverage[dest].any();coverage[dest]=True;target[dest]=a[src]
  id=hashlib.sha256(compressed).hexdigest();frames[id]+=1;stored[id]=n
 assert coverage.all()
 sha=hashlib.sha256(target).hexdigest();assert sha==row['logical_sha256']
 print(row['source'],row['dataset'],'chunks',len(row['chunks']),'logical',target.nbytes,'physical',row['physical_data_bytes'],'wrapper',len(raw)-row['physical_data_bytes'],'unique',len(frames),'unique_bytes',sum(stored.values()),'logical_sha256',sha)
