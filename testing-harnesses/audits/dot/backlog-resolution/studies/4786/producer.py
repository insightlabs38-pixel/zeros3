import pathlib,sys,duckdb,json,hashlib,gzip,random,struct
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True);out=[];sha=lambda b:hashlib.sha256(b).hexdigest();rows=[];rng=random.Random(4786)
for k,n in zip(range(-5,5),[1,2,7,8,15,16,64,256,300,1024]):rows.extend([k]*n)
extra=[100+i%37 for i in range(1024)];rng.shuffle(extra);rows+=extra
for ver in ('v1.5.0','v2.0.0'):
 p=root/(ver+'.duckdb');c=duckdb.connect();c.execute('SET threads=1');c.execute('SET max_vacuum_tasks=0');c.execute(f"ATTACH '{p}' AS d (STORAGE_VERSION '{ver}', BLOCK_SIZE 65536, ROW_GROUP_SIZE 8192)");c.execute('CREATE TABLE d.t (k BIGINT, payload INTEGER)');c.executemany('insert into d.t values (?,?)',[(k,i) for i,k in enumerate(rows)]);c.execute('CREATE INDEX idx ON d.t(k)');c.execute('CHECKPOINT d');c.execute('DELETE FROM d.t WHERE payload%113=0 AND payload>0');c.execute('CHECKPOINT d');rr=c.execute('select k,rowid from d.t order by k,rowid').fetchall();c.execute('DETACH d');c.close();z=p.read_bytes();g=gzip.compress(z,mtime=0,compresslevel=4);f=pathlib.Path(__file__).with_name('fixtures')/(p.name+'.gz');f.write_bytes(g);out.append(dict(profile=ver,file=p.name,sourceSHA=sha(z),sourceBytes=len(z),gzipSHA=sha(g),gzipBytes=len(g),visibleCount=len(rr),rowsSHA=sha(b''.join(struct.pack('<qQ',k,v) for k,v in rr))))
print(json.dumps(out,separators=(',',':')))
