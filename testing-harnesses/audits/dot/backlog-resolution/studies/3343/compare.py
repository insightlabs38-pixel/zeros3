import pathlib,sys,json,hashlib,numpy as np,zstandard as zz,pyarrow as pa,pyarrow.parquet as pq,time
r=pathlib.Path(sys.argv[1]);src=json.load(open('studies/3339/out/source.json'));z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);dec=zz.ZstdDecompressor();out=[];producer=[]
def bitshuffle(a,width):
 return np.packbits(((a[:,None]>>np.arange(width,dtype=a.dtype))&1).astype('u1').T,axis=1,bitorder='little').tobytes()
def bitunshuffle(b,n,width,dt):
 arr=np.unpackbits(np.frombuffer(b,dtype='u1').reshape(width,-1),axis=1,bitorder='little')[:,:n].T.astype(dt)
 return np.sum(arr<<np.arange(width,dtype=dt),axis=1,dtype=dt)
for c in src:
 raw=(r/c['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==c['sha'];width=1 if c['name']=='fashion-u8' else 4 if c['name']=='HAR-f32' else 8;dt=np.dtype('<u'+str(width));u=np.frombuffer(raw,dtype=dt).reshape(c['rows'],c['dimension']);bits=width*8;mask=(1<<bits)-1;sign=1<<(bits-1)
 for block in (32,64,128):
  costs={};tick=time.process_time()
  for i in range(0,len(u),block):
   a=u[i:i+block].ravel();n=len(a);rawb=a.tobytes()
   modes={'raw':rawb,'byte-shuffle':a.view('u1').reshape(n,width).T.copy().tobytes(),'bit-shuffle':bitshuffle(a,bits)}
   for k,b in modes.items():
    compressed=z.compress(b);d=dec.decompress(compressed)
    if k=='byte-shuffle':check=np.frombuffer(d,dtype='u1').reshape(width,n).T.copy().tobytes()
    elif k=='bit-shuffle':check=bitunshuffle(d,n,bits,dt).tobytes()
    else:check=d
    assert check==rawb;costs[k]=costs.get(k,0)+len(compressed)+176
   ordv=np.where(a&sign,~a,a^sign).astype(dt) if width>1 else a
   for high in ([2,4] if width==1 else [8,12,16]):
    shift=bits-high;h=ordv>>shift;lo=ordv&((1<<shift)-1)
    # Independently compressed bit-transposed high and low components,
    # no duplicate source vector bytes; either may be read on its own.
    hb=bitshuffle(h,high);lb=bitshuffle(lo,shift);hf=z.compress(hb);lf=z.compress(lb)
    hv=bitunshuffle(dec.decompress(hf),n,high,dt);lv=bitunshuffle(dec.decompress(lf),n,shift,dt);v=(hv<<shift)|lv
    recon=np.where(v&sign,v^sign,~v).astype(dt) if width>1 else v;assert recon.tobytes()==rawb
    key='split-bitshuffle-'+str(high);costs[key]=costs.get(key,0)+len(hf)+len(lf)+176;costs[key+'-high']=costs.get(key+'-high',0)+len(hf)
  out.append(dict(source=c['name'],block=block,bytes=costs,cpu=time.process_time()-tick))
 if width>1:
  t=pa.table({'embedding':pa.array(u.view('<f'+str(width)).tolist(),type=pa.list_(pa.field('element',pa.float32() if width==4 else pa.float64(),nullable=False)))})
  for bss in (False,True):
   sink=pa.BufferOutputStream();pq.write_table(t,sink,compression='zstd',row_group_size=128,data_page_version='2.0',data_page_size=16384,use_dictionary=False,use_byte_stream_split=bss,write_page_checksum=True,store_schema=False)
   p=sink.getvalue().to_pybytes();read=np.asarray(pq.ParquetFile(pa.BufferReader(p),page_checksum_verification=True).read()['embedding'].to_pylist(),dtype='<f'+str(width));assert read.tobytes()==raw
   producer.append(dict(source=c['name'],bss=bss,bytes=len(p),sha=hashlib.sha256(p).hexdigest(),encodings=list(pq.ParquetFile(pa.BufferReader(p)).metadata.row_group(0).column(0).encodings),exact=True))
print(json.dumps(dict(raw_source_manifest=src,models=out,parquet_producer=producer),indent=2))
