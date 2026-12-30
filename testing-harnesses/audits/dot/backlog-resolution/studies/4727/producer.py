import duckdb,pathlib,sys,hashlib,json,gzip,struct
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);out=[];sha=lambda b:hashlib.sha256(b).hexdigest()
for codec in ('alp','alprd'):
 p=root/(codec+'.duckdb');c=duckdb.connect();c.execute("SET threads=1");c.execute(f"ATTACH '{p}' AS d (STORAGE_VERSION 'v2.0.0',BLOCK_SIZE 65536,ROW_GROUP_SIZE 8192)");c.execute(f"SET force_compression='{codec}'")
 if codec=='alp':
  e="case when i%101=0 then (i+1)*pi()/17 else (i-4096)*0.001 end"
 else:
  e="case when i%11=0 then sin(i*1.2345)*1000 else cos(i*0.00123)*0.000123456789 end"
 c.execute(f"CREATE TABLE d.ctrl AS SELECT i::BIGINT id, ({e})::DOUBLE AS f64, ({e})::FLOAT AS f32 FROM range(8257) r(i)")
 c.execute("CHECKPOINT d");q=c.execute("PRAGMA storage_info('d.ctrl')");a=q.fetchall();names=[x[0] for x in q.description];rows=[dict(zip(names,v)) for v in a];rr=c.execute("select * from d.ctrl order by id").fetchall();h=sha(b''.join(struct.pack('<Qdf',i,d,f) for i,d,f in rr));c.execute("DETACH d");c.close();z=p.read_bytes();g=gzip.compress(z,mtime=0,compresslevel=4);name=codec+'.duckdb.gz';(pathlib.Path(__file__).with_name('fixtures')/name).write_bytes(g);out.append(dict(profile=codec,file=p.name,sourceSHA=sha(z),sourceBytes=len(z),gzip=name,gzipSHA=sha(g),gzipBytes=len(g),blockSize=65536,rowGroup=8192,rows=rows,logicalSHA=h))
print(json.dumps(dict(rows=out),separators=(',',':')))
