import pathlib,sys,io,zipfile,hashlib,json,struct,numpy as np,pyarrow as pa,pyarrow.parquet as pq,time
p=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);b=p.read_bytes();pin='c00b803081a5c797cd5e4b83700a9810b38d53d9d84e01917e090e1fdbc81031';assert hashlib.sha256(b).hexdigest()==pin
f=zipfile.ZipFile(io.BytesIO(b));nested=f.read('UCI HAR Dataset.zip');z=zipfile.ZipFile(io.BytesIO(nested))
train=z.read('UCI HAR Dataset/train/X_train.txt');test=z.read('UCI HAR Dataset/test/X_test.txt')
allx=np.loadtxt(io.BytesIO(train));allq=np.loadtxt(io.BytesIO(test));assert allx.shape==(7352,561) and allq.shape==(2947,561)
rows=np.linspace(0,len(allx)-1,2048,dtype='i4');held=np.linspace(0,len(allq)-1,16,dtype='i4');src=allx[rows];query=allq[held];assert np.isfinite(src).all() and np.isfinite(query).all()
s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('def project(')])
results=[]
for mode,dtype,typ in [('f32','<f4',pa.float32()),('f64','<f8',pa.float64())]:
 x=src.astype(dtype);q=query.astype(dtype);t=pa.table({'embedding':pa.array(x.tolist(),type=pa.list_(pa.field('element',typ,nullable=False)))})
 sink=pa.BufferOutputStream();pq.write_table(t,sink,compression='zstd',row_group_size=128,data_page_version='2.0',data_page_size=16384,use_dictionary=False,write_page_checksum=True,store_schema=False)
 orig=sink.getvalue().to_pybytes();n=struct.unpack_from('<I',orig,len(orig)-8)[0];off=len(orig)-8-n;r=Reader(orig,off);f=r.st();assert r.at==len(orig)-8;g=val(f,2)[1][1];assert val(g,4)==b'embedding' and val(g,10)=={3:(12,{})};setv(g,10,{20:(12,{1:(5,561)})});footer=st(f);wire=orig[:off]+footer+struct.pack('<I',len(footer))+b'PAR1';(out/(mode+'.parquet')).write_bytes(wire)
 check=np.asarray(pq.ParquetFile(pa.BufferReader(orig),page_checksum_verification=True).read()['embedding'].to_pylist(),dtype=dtype);assert check.tobytes()==x.tobytes()
 # Exact integer lattice for the actual binary values, not rounded
 # reductions; source and query values share the minimum binary exponent.
 t0=time.process_time()
 def dy(v):n,d=float(v).as_integer_ratio();return n,-(d.bit_length()-1)
 pairs={float(v):dy(v)for v in np.unique(np.concatenate([x.ravel(),q.ravel()]))};exp=min(e for n,e in pairs.values());lut={v:n<<(e-exp) for v,(n,e)in pairs.items()};data=[[lut[float(v)]for v in row]for row in x];qs=[[lut[float(v)]for v in row]for row in q];metrics=[];maxbits=0
 for i,qu in enumerate(qs):
  dist=[(sum((a-b)**2 for a,b in zip(v,qu)),j)for j,v in enumerate(data)];maxbits=max(maxbits,max(v.bit_length()for v,j in dist));top=sorted(dist)[:10];metrics.append(dict(query=q[i].tobytes().hex(),original_test_row=int(held[i]),top=[dict(row=j,mantissa=str(v))for v,j in top]))
 results.append(dict(mode=mode,file=mode+'.parquet',sha=sha(wire),bytes=len(wire),source_body_sha=sha(orig[:off]),original_sha=sha(orig),physical_external_exact=True,native_annotation=False,rows=len(x),dimension=x.shape[1],groups=16,binary_exponent=2*exp,max_distance_bits=maxbits,oracle_cpu=time.process_time()-t0,queries=metrics))
print(json.dumps(dict(dataset='UCI Human Activity Recognition Using Smartphones, Anguita et al. 2013, DOI 10.24432/C54S4K',archive_sha=pin,train_sha=sha(train),test_sha=sha(test),source_rows=rows.tolist(),heldout_rows=held.tolist(),receipts=results),separators=(',',':')))
