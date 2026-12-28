import pathlib,sys,json,hashlib,pyarrow.parquet as pq,pyarrow as pa,numpy as np
p=pathlib.Path(sys.argv[1]);assert hashlib.sha256(p.read_bytes()).hexdigest()=='b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0'
f=pq.ParquetFile(p);out=dict(pyarrow=pa.__version__,rows=f.metadata.num_rows,groups=f.metadata.num_row_groups,columns=f.schema.names,plain=[])
for gi in range(f.metadata.num_row_groups):
 g=f.read_row_group(gi,columns=['float_plain','double_plain']);row={}
 for k,dt in [('float_plain','<u4'),('double_plain','<u8')]:
  a=g[k].combine_chunks();valid=a.is_valid().to_numpy(zero_copy_only=False);bits=np.frombuffer(a.buffers()[1],dtype=dt,count=len(a));raw=bits[valid].tobytes();row[k]=dict(rows=len(a),nonnull=int(valid.sum()),sha=hashlib.sha256(raw).hexdigest(),nulls=np.flatnonzero(~valid).tolist())
 out['plain'].append(row)
try:f.read(columns=['float_alp_1024']);out['alp_read']='supported'
except Exception as e:out['alp_read']=type(e).__name__+': '+str(e)
print(json.dumps(out,indent=2))
