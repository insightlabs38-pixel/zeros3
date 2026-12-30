import pathlib,sys,duckdb,json,hashlib,gzip,random,struct
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True);out=[];sha=lambda b:hashlib.sha256(b).hexdigest();rng=random.Random(4773);keys={-(1<<63),(1<<63)-1,-1,0,1}
for base,n in [(-900000,4),(-5000,12),(5000,33),(900000,256),(1000000,3),(1000001,8),(1000002,47)]:
 for k in rng.sample(range(256),n):keys.add(base*65536+k)
for i in range(1200):keys.add(rng.randrange(-(1<<63),(1<<63)))
keys=sorted(keys);rng.shuffle(keys);orig=[(x,i) for i,x in enumerate(keys)]
for ver in ('v1.5.0','v2.0.0'):
 p=root/(ver+'.duckdb');c=duckdb.connect();c.execute('SET threads=1');c.execute('SET max_vacuum_tasks=0');c.execute(f"ATTACH '{p}' AS d (STORAGE_VERSION '{ver}', BLOCK_SIZE 65536, ROW_GROUP_SIZE 8192)");c.execute('CREATE TABLE d.t (k BIGINT, payload INTEGER)');c.executemany('insert into d.t values (?,?)',orig);c.execute('CREATE UNIQUE INDEX idx ON d.t(k)');c.execute('CHECKPOINT d');c.execute('DELETE FROM d.t WHERE payload%31=0');c.executemany('insert into d.t values (?,?)',[(x,100000+i) for i,x in enumerate([-70000001,-70000003,70000001,70000003])]);c.execute('CHECKPOINT d');rows=c.execute('select k,rowid from d.t order by k').fetchall();c.execute('DETACH d');c.close();z=p.read_bytes();g=gzip.compress(z,mtime=0,compresslevel=4);f=pathlib.Path(__file__).with_name('fixtures')/(p.name+'.gz');f.write_bytes(g);out.append(dict(profile=ver,file=p.name,sourceSHA=sha(z),sourceBytes=len(z),gzipSHA=sha(g),gzipBytes=len(g),visibleCount=len(rows),rowsSHA=sha(b''.join(struct.pack('<qQ',k,v) for k,v in rows))))
print(json.dumps(out,separators=(',',':')))
