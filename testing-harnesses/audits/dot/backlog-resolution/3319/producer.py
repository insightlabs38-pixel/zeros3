import pathlib,sys,hashlib,json,struct,gzip,numpy as np,pyarrow as pa,pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);b=src.read_bytes();assert hashlib.sha256(b).hexdigest()=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073';raw=gzip.decompress(b);assert struct.unpack('>IIII',raw[:16])==(2051,10000,28,28);img=np.frombuffer(raw,dtype=np.uint8,offset=16).reshape(10000,784)[:512]
s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('def project(')])
receipts=[];manifest={}
for mode,typ,dtype,source,data_v,nullable_elem in [
 ('u8',pa.uint8(),'<i4',img,'1.0',False),('f32',pa.float32(),'<f4',img.astype('f4')/np.float32(255),'2.0',False),('f16',pa.float16(),'<f2',(img.astype('f4')/np.float32(255)).astype('f2'),'2.0',False),
 ('bad-length',pa.float32(),'<f4',img[:5].astype('f4'),'2.0',False),('bad-finite',pa.float32(),'<f4',img[:5].astype('f4'),'2.0',False),('bad-schema',pa.uint8(),'<i4',img[:2],'1.0',True)]:
 rows=[None if i%31==30 else v.tolist()for i,v in enumerate(source)]
 if mode=='bad-length':rows[1]=rows[1][:-1];rows[2]=[];rows[3]=None
 if mode=='bad-finite':rows[1][17]=float('nan');rows[2][5]=float('inf');rows[3][8]=float('-inf');rows[4][10]=-0.0
 if mode=='bad-schema':rows[0][0]=None
 t=pa.table({'embedding':pa.array(rows,type=pa.list_(pa.field('element',typ,nullable=nullable_elem)))})
 sink=pa.BufferOutputStream();pq.write_table(t,sink,compression='zstd',row_group_size=64,data_page_version=data_v,data_page_size=4096,use_dictionary=False,write_page_checksum=True,store_schema=False)
 b=sink.getvalue().to_pybytes();n=struct.unpack_from('<I',b,len(b)-8)[0];off=len(b)-8-n;r=Reader(b,off);f=r.st();assert r.at==len(b)-8
 g=val(f,2)[1][1];assert val(g,4)==b'embedding'and val(g,5)==1 and val(g,6)==3 and val(g,10)=={3:(12,{})};setv(g,10,{20:(12,{1:(5,784)})});meta=st(f);wire=b[:off]+meta+struct.pack('<I',len(meta))+b'PAR1';p=out/(mode+'.parquet');p.write_bytes(wire)
 # Controlled annotation only; independent original producer physical read.
 ext=pq.ParquetFile(pa.BufferReader(b),page_checksum_verification=True).read()['embedding'].to_pylist()
 expected=[]
 for x,y in zip(rows,ext):
  if x is None:assert y is None;expected.append(None);continue
  assert len(x)==len(y)
  if nullable_elem:
   assert x==y;expected.append(None);continue
  a=np.asarray(x,dtype=dtype);z=np.asarray(y,dtype=dtype);assert a.tobytes()==z.tobytes();expected.append(dict(n=len(y),sha=sha(z.tobytes()),finite=bool(np.isfinite(z).all())))
 manifest[mode]=expected;receipts.append(dict(mode=mode,file=p.name,sha=sha(wire),bytes=len(wire),rows=len(rows),groups=len(val(f,4)[1]),body_sha=sha(b[:off]),body_bytes=off,source_sha=sha(b),native_annotation=False,controlled_metadata_only=True))
(out/'expected.json').write_text(json.dumps(manifest,separators=(',',':'))+'\n')
print(json.dumps(dict(source_sha='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073',expected_sha=sha((out/'expected.json').read_bytes()),receipts=receipts),indent=2))
