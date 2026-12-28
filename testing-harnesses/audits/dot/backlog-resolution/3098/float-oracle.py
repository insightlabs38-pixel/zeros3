import pathlib,sys,json,hashlib,struct,zlib,zstandard,numpy as np
sys.path.insert(0,'studies/3064');from ifd import parse
# The independent LZW decoder is shared solely as a codec reference.
exec(open('studies/3065/cog-decode.py').read().split('root=pathlib.Path(sys.argv[1])')[0])
root=pathlib.Path(sys.argv[1]);out=[]
for oracle in json.load(open('studies/3097/out/result.json')):
 p=root/oracle['file'];b=p.read_bytes();assert sha(b)==oracle['wire_sha'];o,big,h,ds=parse(b);assert len(ds)==1;d=ds[0]['tags'];val=lambda k,default=None:d[k]['values'][0] if k in d else default
 w,h=val(256),val(257);samples=val(277);bps=oracle['bits']//8;planar=val(284)==2;assert val(317)==3 and set(d[258]['values'])=={bps*8} and set(d[339]['values'])=={3}
 tw,th=val(322,w),val(323,val(278));tiled=322 in d;cols=(w+tw-1)//tw;rows=(h+th-1)//th;per=cols*rows;offs=d[324 if tiled else 273]['values'];counts=d[325 if tiled else 279]['values'];assert len(offs)==len(counts)==per*(samples if planar else 1)
 a=np.zeros((samples,h,w,bps),dtype='u1');rr=[]
 for i,(off,n) in enumerate(zip(offs,counts)):
  band=i//per if planar else 0;j=i%per;y,x=divmod(j,cols);ph=th if tiled else min(th,h-y*th);stride=1 if planar else samples;size=tw*ph*stride*bps;payload=b[off:off+n];c=val(259)
  if c==8:r=zlib.decompress(payload)
  elif c==50000:r=zd.decompress(payload,max_output_size=size)
  elif c==5:r=lzw(payload,size)
  else:raise ValueError(c)
  assert len(r)==size
  # Byte differencing crosses plane boundaries in each full row. Plane order
  # is significant-byte first, independent of the surrounding TIFF endian.
  step=np.frombuffer(r,dtype='u1').reshape(ph,-1,stride)
  accum=np.cumsum(step,axis=1,dtype=np.uint8).reshape(ph,bps,tw*stride)
  little=accum[:,::-1,:].transpose(0,2,1).copy().reshape(ph,tw,stride,bps)
  rh,rw=min(ph,h-y*th),min(tw,w-x*tw);visible=little[:rh,:rw]
  if planar:a[band,y*th:y*th+rh,x*tw:x*tw+rw]=visible[:,:,0,:]
  else:a[:,y*th:y*th+rh,x*tw:x*tw+rw]=visible.transpose(2,0,1,3)
  rr.append(dict(block=i,wire_sha=sha(payload),predictor_sha=sha(r),visible_sha=sha(visible.tobytes()),physical=[ph,tw,stride],visible=[rh,rw,stride],band=band))
 assert sha(a.tobytes())==oracle['logical_sha'],p
 out.append(dict(file=p.name,wire_sha=oracle['wire_sha'],bits=oracle['bits'],planar=planar,tiled=tiled,compression=val(259),source_matches=oracle['source_matches'],blocks=rr,logical_sha=oracle['logical_sha']))
print(json.dumps(out,indent=2))
