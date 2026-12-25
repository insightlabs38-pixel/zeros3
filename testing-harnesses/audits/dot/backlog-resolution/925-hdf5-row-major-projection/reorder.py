#!/usr/bin/env python3
"""Exact decoded HDF5 chunk layout projection including nonvisible padded cells.
This is not a DEFLATE re-encoder. Unit924 independently verifies original compressed bitstreams.
"""
import pathlib,json,hashlib,zlib,numpy as np,math
p=pathlib.Path(__file__).resolve().parent;w=p.parent;corpus=w/'stem918-corpus';out=w/'hdf925-canonical'
rows=json.loads((w/'hdfgeometry923-study/geometry.json').read_text());report=[]
for row in rows:
 raw=(corpus/row['source']).read_bytes();shape=tuple(row['shape']);cs=tuple(row['chunk_shape']);item=row['itemsize'];n=math.prod(cs);shuffled=any(x['code']==2 for x in row['filters'])
 arr=np.empty(shape+(item,),dtype=np.uint8);coverage=np.zeros(shape,dtype=np.bool_);pad=bytearray();entries=[]
 for ch in row['chunks']:
  r=raw[ch['offset']:ch['offset']+ch['bytes']];assert hashlib.sha256(r).hexdigest()==ch['sha256']
  d=zlib.decompress(r);assert len(d)==n*item
  plain=np.frombuffer(d,dtype=np.uint8).reshape(item,-1).T.copy() if shuffled else np.frombuffer(d,dtype=np.uint8).reshape(-1,item)
  chunk=plain.reshape(cs+(item,))
  hi=tuple(min(a+b,c) for a,b,c in zip(ch['coord'],cs,shape));valid=tuple(b-a for a,b in zip(ch['coord'],hi))
  src=tuple(slice(0,v) for v in valid);dst=tuple(slice(a,b) for a,b in zip(ch['coord'],hi))
  assert not coverage[dst].any();coverage[dst]=True;arr[dst]=chunk[src]
  m=np.ones(cs,dtype=np.bool_);m[src]=False
  extra=chunk[m].tobytes();entries.append(dict(coord=ch['coord'],valid=valid,pad_off=len(pad),pad_len=len(extra),decoded_sha=hashlib.sha256(d).hexdigest()));pad.extend(extra)
 assert coverage.all();assert hashlib.sha256(arr).hexdigest()==row['logical_sha256']
 for e in entries:
  coord=e['coord'];v=e['valid'];src=tuple(slice(a,a+b) for a,b in zip(coord,v));dst=tuple(slice(0,n) for n in v)
  chunk=np.empty(cs+(item,),dtype=np.uint8);chunk[dst]=arr[src];m=np.ones(cs,dtype=np.bool_);m[dst]=False
  extra=pad[e['pad_off']:e['pad_off']+e['pad_len']];chunk[m]=np.frombuffer(extra,dtype=np.uint8).reshape(-1,item)
  payload=chunk.reshape(-1,item).T.copy().tobytes() if shuffled else chunk.tobytes()
  assert hashlib.sha256(payload).hexdigest()==e['decoded_sha']
 stem=row['source'];(out/(stem+'.array')).write_bytes(arr.tobytes());(out/(stem+'.pad')).write_bytes(pad)
 summary=dict(source=stem,array_bytes=arr.nbytes,array_sha256=hashlib.sha256(arr).hexdigest(),padding_bytes=len(pad),padding_nonzero=sum(x!=0 for x in pad),padding_sha256=hashlib.sha256(pad).hexdigest(),chunks=len(entries),chunk_shape=cs,shape=shape,itemsize=item,source_order_shuffle=shuffled,entries=entries)
 report.append(summary);print(stem,'logical',arr.nbytes,'pad',len(pad),'nonzero',summary['padding_nonzero'],'complete exact reconstructed decoded chunks',len(entries))
(p/'projection.json').write_text(json.dumps(report,indent=2)+'\n')
