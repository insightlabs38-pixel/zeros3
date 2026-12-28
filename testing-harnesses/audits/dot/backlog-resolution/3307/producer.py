import pathlib,sys,json,hashlib,struct,pyarrow as pa,pyarrow.parquet as pq,chdb
raw=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
s=pathlib.Path('studies/3250/bloom-project.py').read_text();exec(s[:s.index('def project(')])
source=json.load(open('studies/3138/out/result.json'));receipts=[]
assert chdb.__version__=='26.12.0'
assert str(chdb.query('SELECT version()','CSV')).strip()=='"26.12.1.1"'
for x in source['modes']:
 p=raw/x['file'];src=p.read_bytes();assert sha(src)==x['wire_sha'];expected=pq.ParquetFile(p).read()
 query=f"SELECT id, asset FROM file('{p}','Parquet') ORDER BY id SETTINGS output_format_parquet_write_file_logical_type=1, output_format_parquet_row_group_size=128, output_format_parquet_compression_method='zstd', max_threads=1, output_format_parquet_parallel_encoding=0"
 buf=chdb.query(query,'Parquet').bytes();q=out/(x['mode']+'-file.parquet');q.write_bytes(buf)
 n=struct.unpack_from('<I',buf,len(buf)-8)[0];off=len(buf)-8-n;r=Reader(buf,off);footer=r.st();assert r.at==len(buf)-8
 fields=val(footer,2)[1];groups=[v for v in fields if 10 in v and 19 in val(v,10)];assert len(groups)==1 and val(groups[0],4)==b'asset' and val(groups[0],10)=={19:(12,{})}
 # The physical compatibility copy exists only in memory. Do not alter the producer file.
 del groups[0][10];f=st(footer);compat=buf[:off]+f+struct.pack('<I',len(f))+b'PAR1';actual=pq.ParquetFile(pa.BufferReader(compat)).read();assert actual['id'].to_pylist()==expected['id'].to_pylist()
 assert actual['asset'].to_pylist()==expected['asset'].to_pylist()
 # Independently have the actual FILE-aware producer read its own physical groups.
 check=f"SELECT count(),sum(ifNull(length(asset.inline),0)),sum(ifNull(asset.size,0)) FROM file('{q}','Parquet') SETTINGS max_threads=1, output_format_parquet_parallel_encoding=0"
 vals=list(map(int,str(chdb.query(check,'CSV')).strip().split(',')))
 expect=expected['asset'].to_pylist();assert vals==[len(expect),sum(len(z['inline'] or b'')for z in expect),sum(z['size'] or 0 for z in expect)]
 receipts.append(dict(mode=x['mode'],source_sha=x['wire_sha'],file=q.name,wire_bytes=len(buf),wire_sha=sha(buf),row_groups=len(val(footer,4)[1]),rows=len(expect),inline_bytes=vals[1],locator_bytes=vals[2],file_annotation=19,body_prefix_bytes=off,independent_physical_exact=True,producer_read_exact=True))
print(json.dumps(dict(producer='ClickHouse 26.12.1.1 via chdb-core 26.12.0',wheel_sha='018fd6d957fa9c3d70f1aa93cad9c0aa944a38187eb57a7273b6c6d0a8539e4d',receipts=receipts),indent=2))
