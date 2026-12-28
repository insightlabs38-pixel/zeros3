import pathlib,sys,struct,json,hashlib,zlib,zstandard,numpy as np,subprocess
sys.path.insert(0,'studies/3064');from ifd import parse,sha
zd=zstandard.ZstdDecompressor()
def lzw(data,limit):
 pos=0;width=9;dictionary={i:bytes([i]) for i in range(256)};nextcode=258;prev=None;out=bytearray()
 def bits(k):
  nonlocal pos
  assert pos+k<=len(data)*8;v=0
  for _ in range(k):v=(v<<1)|((data[pos//8]>>(7-pos%8))&1);pos+=1
  return v
 while True:
  c=bits(width)
  if c==256:dictionary={i:bytes([i]) for i in range(256)};width=9;nextcode=258;prev=None;continue
  if c==257:break
  if c in dictionary:v=dictionary[c]
  else:assert prev is not None and c==nextcode;v=prev+prev[:1]
  assert len(out)+len(v)<=limit;out.extend(v)
  if prev is not None and nextcode<4096:
   dictionary[nextcode]=prev+v[:1];nextcode+=1
   if width<12 and nextcode==(1<<width)-1:width+=1
  prev=v
 assert len(out)==limit;return bytes(out)
root=pathlib.Path(sys.argv[1]);source=json.load(open('studies/3067/out/result.json'));oracle={source['file']:dict(wire_sha=source['sha'],data_sha=source['data_sha'],mask_sha=source['mask_sha'],overviews=[])};out=[]
for f in [root/'sparse-deflate.tif']:
 b=f.read_bytes();order,big,head,ifs=parse(b);assert sha(b)==oracle[f.name]['wire_sha'];cog=f.name.startswith('cog');drows=[];ranges=[]
 for d in ifs:
  t=d['tags'];val=lambda k,default=None:t[k]['values'][0] if k in t else default;w,h=val(256),val(257);tw,th=val(322),val(323);samples=val(277);kind=val(254,0);compression=val(259);pred=val(317,1);bits=t[258]['values'];assert val(284,1)==1 and len(bits)==samples and len(set(bits))==1;mask=kind&4!=0;assert bits[0]==(1 if mask else 16);cols=(w+tw-1)//tw;rows=(h+th-1)//th;offsets=t[324]['values'];counts=t[325]['values'];assert len(offsets)==len(counts)==cols*rows;array=np.zeros((h,w,samples),dtype='u1' if mask else '<i2');rr=[]
  for j,(off,n) in enumerate(zip(offsets,counts)):
   if off==0 and n==0:
    y,x=divmod(j,cols);rh,rw=min(th,h-y*th),min(tw,w-x*tw);fill=0 if mask else -9999;array[y*th:y*th+rh,x*tw:x*tw+rw]=fill;rr.append(dict(tile=j,x=x,y=y,byte_range=[0,0],present=False,fill=fill,visible_shape=[rh,rw,samples]));continue
   assert n>0 and 0<off<=len(b)-n;payload=b[off:off+n];ranges.append((off,off+n))
   if cog:assert off>=4 and off+n+4<=len(b) and struct.unpack_from('<I',b,off-4)[0]==n and b[off+n:off+n+4]==payload[-4:]
   size=(tw+7)//8*th if mask else tw*th*samples*2
   if compression==8:raw=zlib.decompress(payload)
   elif compression==50000:raw=zd.decompress(payload,max_output_size=size)
   elif compression==5:raw=lzw(payload,size)
   else:raise AssertionError(compression)
   assert len(raw)==size
   if mask:assert pred==1;tile=np.unpackbits(np.frombuffer(raw,dtype='u1').reshape(th,(tw+7)//8),axis=1,bitorder='big')[:,:tw].reshape(th,tw,1)*255
   else:
    v=np.frombuffer(raw,dtype=order+'u2').reshape(th,tw,samples);tile=(np.cumsum(v,axis=1,dtype=np.uint16) if pred==2 else v).view('i2')
   y,x=divmod(j,cols);rh,rw=min(th,h-y*th),min(tw,w-x*tw);array[y*th:y*th+rh,x*tw:x*tw+rw]=tile[:rh,:rw];rr.append(dict(tile=j,x=x,y=y,byte_range=[off,off+n],compressed_sha=sha(payload),decoded_sha=sha(raw),visible_sha=sha(tile[:rh,:rw].tobytes()),visible_shape=[rh,rw,samples]))
  if not mask:raw=array.transpose(2,0,1).copy().astype('<i2').tobytes();ref=oracle[f.name]['data_sha'] if not kind&1 else next(x['sha'] for x in oracle[f.name]['overviews'] if x['size']==[w,h]);assert sha(raw)==ref
  else:
   raw=array[:,:,0].tobytes()
   if not kind&1:ref=oracle[f.name]['mask_sha']
   else:
    idx=next(x['index'] for x in oracle[f.name]['overviews'] if x['size']==[w,h]);target=root/f'{f.stem}-overview-mask{idx}.dat';subprocess.run(['gdal_translate','-q','-of','ENVI','-ovr',str(idx),'-b','mask',str(f),str(target)],check=True,capture_output=True);ref=sha(target.read_bytes())
   assert sha(raw)==ref
  drows.append(dict(ifd=d['offset'],kind=kind,width=w,height=h,tile_width=tw,tile_height=th,samples=samples,compression=compression,predictor=pred,logical_sha=ref,tiles=rr))
 sr=sorted(ranges);assert all(x[1]<=y[0] for x,y in zip(sr,sr[1:]));out.append(dict(file=f.name,bigtiff=big,cog=cog,wire_sha=sha(b),ifds=drows))
print(json.dumps(out,indent=2))
