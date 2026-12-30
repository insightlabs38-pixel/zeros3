import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();cluster=dest/'throwaway';assert not cluster.exists()
p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1','--data-checksums'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
q=["CREATE EXTENSION vector;","CREATE TABLE h(k integer NOT NULL,v vector(32)) WITH(autovacuum_enabled=false);","CREATE TABLE f(k integer NOT NULL,v vector(32)) WITH(autovacuum_enabled=false);","INSERT INTO h SELECT i,(SELECT array_agg(((i*13+j*17+i*j*7)%10007-5003)::real/401 ORDER BY j)::vector FROM generate_series(1,32) g(j)) FROM generate_series(1,1600) g(i);","INSERT INTO f SELECT * FROM h;","CREATE INDEX h_idx ON h USING hnsw(v vector_l2_ops) WITH(m=8,ef_construction=32);","CREATE INDEX f_idx ON f USING ivfflat(v vector_l2_ops) WITH(lists=16);"]
for t in ('h','f'):q+=[f"DELETE FROM {t} WHERE k%8=0;",f"UPDATE {t} SET v=(SELECT array_agg(((k*23+j*29+k*j*3)%9973-4986)::real/337 ORDER BY j)::vector FROM generate_series(1,32) g(j)) WHERE k%5=0;",f"VACUUM (DISABLE_PAGE_SKIPPING) {t};"]
q+=["CHECKPOINT;"];sql(q,dest/'setup.log')
out=[]
for t,kind in [('h','hnsw'),('f','ivf')]:
 sd=dest/kind;sd.mkdir(exist_ok=True);q=[copy(f"SELECT k,ctid::text,encode(vector_send(v),'hex') wire FROM {t} ORDER BY k",sd/'visible.csv'),copy(f"SELECT pg_relation_filepath('{t}_idx') path",sd/'path.csv')]
 for qi in range(4):
  expr=f"(SELECT array_agg(((j*{17+qi*11})%37-18)::real/3 ORDER BY j)::vector FROM generate_series(1,32) g(j))"
  q+=["SET enable_indexscan=off;","SET enable_bitmapscan=off;","SET enable_seqscan=on;",copy(f"SELECT k,v <-> {expr} distance FROM {t} ORDER BY v <-> {expr}, k LIMIT 32",sd/f'q{qi}-exact.csv'),"SET enable_seqscan=off;","SET enable_indexscan=on;"]
  for n in ([8,16,32,64,128] if kind=='hnsw' else [1,2,4,8,16]):
   setting='hnsw.ef_search' if kind=='hnsw' else 'ivfflat.probes';q+=[f"SET {setting}={n};",f"EXPLAIN (COSTS OFF) SELECT k FROM {t} ORDER BY v <-> {expr} LIMIT 32;",copy(f"SELECT k,v <-> {expr} distance FROM {t} ORDER BY v <-> {expr} LIMIT 32",sd/f'q{qi}-{n}.csv')]
 q+=["CHECKPOINT;"];sql(q,sd/'queries.log');s=next(csv.DictReader(open(sd/'path.csv')))['path'];shutil.copyfile(cluster/s,sd/'index.bin');log=(sd/'queries.log').read_text();assert log.count('Index Scan using '+t+'_idx')>=20,(kind,log[-3000:])
 fs=[]
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv','.log'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);archive=f'{kind}-{f.name}.gz';(fixture/archive).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
 out.append(dict(stage=kind,files=fs))
shutil.rmtree(cluster);print(json.dumps(out,separators=(',',':')))
