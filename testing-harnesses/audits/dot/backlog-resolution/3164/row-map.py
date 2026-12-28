import pathlib,sys,json,hashlib,struct,numpy as np,pyarrow.parquet as pq
src=pathlib.Path(sys.argv[1]);root=src.parent/'pages';b=src.read_bytes()
assert hashlib.sha256(b).hexdigest()=='b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0'
f=pq.ParquetFile(src);out=[]
for x in json.load(open('studies/3159/out/result.json')):
 a=f.read_row_group(x['group'],columns=['float_plain' if x['width']==4 else 'double_plain']).column(0).combine_chunks()
 indices=np.flatnonzero(a.is_valid().to_numpy(zero_copy_only=False)).astype('<i8')
 assert len(indices)==x['nonnull']
 v=(root/x['file']).read_bytes();vs=1<<v[2]
 count=len(x['vectors']);offsets=list(struct.unpack_from('<'+'I'*count,v,7));ends=offsets[1:]+[len(v)-7]
 x['row_sha']=[hashlib.sha256(indices[i*vs:(i+1)*vs].tobytes()).hexdigest() for i in range(count)]
 x['vector_bytes']=[d-c for c,d in zip(offsets,ends)]
 x['rows']=len(a);out.append(x)
print(json.dumps(out,indent=2))
