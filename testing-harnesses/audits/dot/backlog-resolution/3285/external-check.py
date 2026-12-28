import pathlib,sys,json,hashlib,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=base/'zs-pq-indexwindows3285';f=pq.ParquetFile(base/'zs-pq-bloom3254'/'airport-zstd.parquet',page_checksum_verification=True);r=[]
for i,sel in enumerate([[0,3],[3,0],[0,1,2,3],[0],[3]]):
 expected=pa.concat_tables([f.read_row_group(j)for j in sel])
 for j in [0,1]:
  p=out/f'{i}-{j}.parquet';g=pq.ParquetFile(p,page_checksum_verification=True);assert g.read().equals(expected)
  r.append(dict(file=p.name,selected=sel,rows=expected.num_rows,sha=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size))
print(json.dumps(r,indent=2))
