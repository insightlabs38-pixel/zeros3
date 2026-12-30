import pathlib,sys,duckdb,json,struct,hashlib,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);p=root/'rle.duckdb';c=duckdb.connect();c.execute("SET threads=1");c.execute(f"ATTACH '{p}' AS d (STORAGE_VERSION 'v2.0.0', BLOCK_SIZE 65536,ROW_GROUP_SIZE 131072)");c.execute("SET force_compression='rle'")
c.execute("""CREATE TABLE d.ctrl AS SELECT i::BIGINT id,
 CASE WHEN i<70000 THEN -2 ELSE 7 END::TINYINT AS s8,
 CASE WHEN i<71000 THEN -100 ELSE 300 END::SMALLINT AS s16,
 CASE WHEN i<72000 THEN 4000000000 ELSE 1 END::UINTEGER AS u32,
 CASE WHEN i<73000 THEN -9000000000 ELSE 9000000000 END::BIGINT AS s64,
 CASE WHEN i<74000 THEN CAST('-0.0' AS DOUBLE) ELSE CAST('0.0' AS DOUBLE) END AS f64,
 CASE WHEN i<75000 THEN CAST('-0.0' AS FLOAT) ELSE CAST('0.0' AS FLOAT) END AS f32, CASE WHEN i<76000 THEN CAST('-12345678901234567890123456789' AS HUGEINT) ELSE CAST('12345678901234567890123456789' AS HUGEINT) END AS h128
 FROM range(100003) r(i)""")
c.execute("CHECKPOINT d");q=c.execute("PRAGMA storage_info('d.ctrl')");a=q.fetchall();names=[x[0] for x in q.description];rows=[dict(zip(names,v)) for v in a];rr=c.execute('select * from d.ctrl order by id').fetchall();h=hashlib.sha256(b''.join(struct.pack('<QbhIqdf',*v[:-1])+(v[-1]&((1<<128)-1)).to_bytes(16,'little') for v in rr)).hexdigest();c.execute("DETACH d");c.close();z=p.read_bytes();g=gzip.compress(z,mtime=0,compresslevel=4);(pathlib.Path(__file__).with_name('fixtures')/'rle.duckdb.gz').write_bytes(g);sha=lambda b:hashlib.sha256(b).hexdigest();print(json.dumps(dict(file=p.name,sourceSHA=sha(z),sourceBytes=len(z),gzipSHA=sha(g),gzipBytes=len(g),blockSize=65536,rowGroup=131072,logicalSHA=h,rows=rows),separators=(',',':')))
