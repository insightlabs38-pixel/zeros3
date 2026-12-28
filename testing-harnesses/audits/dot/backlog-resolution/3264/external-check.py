import pathlib,sys,json,hashlib,pyarrow as pa,pyarrow.parquet as pq
b=pathlib.Path(sys.argv[1]);out=b/'zs-pq-incumbent-bloom3264';rows=[]
for group,name,selected in [('3249','data_index_bloom_encoding_stats.parquet',[0]),('3249','data_index_bloom_encoding_with_length.parquet',[0]),('3254','airport-zstd.parquet',[0,2]),('3254','airport-gzip.parquet',[1,3])]:
 a=pq.ParquetFile(b/f'zs-pq-bloom{group}'/name,page_checksum_verification=True);f=pq.ParquetFile(out/name,page_checksum_verification=True)
 exp=pa.concat_tables([a.read_row_group(i)for i in selected]);got=f.read();assert got.equals(exp)
 p=out/name;rows.append(dict(file=name,selected=selected,rows=got.num_rows,bytes=p.stat().st_size,sha=hashlib.sha256(p.read_bytes()).hexdigest()))
print(json.dumps(rows,indent=2))
