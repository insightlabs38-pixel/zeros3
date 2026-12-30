import duckdb,pathlib,sys,json,hashlib,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);p=root/'strings.duckdb';c=duckdb.connect();c.execute("SET threads=1");c.execute(f"ATTACH '{p}' AS d (STORAGE_VERSION 'v2.0.0', BLOCK_SIZE 65536,ROW_GROUP_SIZE 8192)");c.execute("SET force_compression='dict_fsst'")
c.execute("""CREATE TABLE d.strings AS SELECT i::BIGINT AS id,
 ('unique/'||i::VARCHAR||'/common-prefix with repeated field definitions and metadata/終わり') AS unique_str,
 CASE WHEN i%19=0 THEN NULL WHEN i%13=0 THEN '' ELSE ('category-'||(i%13)::VARCHAR) END AS low,
 ('record/'||(i%1000)::VARCHAR||'/code pipeline repeated source line with variable identifier and common words') AS repeated
 FROM range(8192) r(i)""")
c.execute("CHECKPOINT d");q=c.execute("PRAGMA storage_info('d.strings')");a=q.fetchall();keys=[x[0] for x in q.description];rows=[dict(zip(keys,x)) for x in a];rr=c.execute("select * from d.strings order by id").fetchall();c.execute("DETACH d");c.close();z=p.read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();g=gzip.compress(z,mtime=0,compresslevel=4);fixture=pathlib.Path(__file__).with_name('fixtures')/'strings.duckdb.gz';fixture.write_bytes(g);print(json.dumps(dict(file=p.name,sourceSHA=sha(z),sourceBytes=len(z),gzipSHA=sha(g),gzipBytes=len(g),blockSize=65536,rowGroup=8192,logicalSHA=sha(json.dumps(rr,ensure_ascii=False,separators=(',',':')).encode()),rows=rows),ensure_ascii=False,separators=(',',':')))
