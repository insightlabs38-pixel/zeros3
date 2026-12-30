import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();cluster=dest/'throwaway';assert not cluster.exists()
p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1','--data-checksums'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
stages=[('A',["CREATE EXTENSION vector;","CREATE EXTENSION pageinspect;","CREATE TABLE embeddings(k integer NOT NULL,v vector(32)) WITH(autovacuum_enabled=false);","INSERT INTO embeddings SELECT i,(SELECT array_agg(((i%192*13+j*17)%333-166)::real/19 ORDER BY j)::vector FROM generate_series(1,32) g(j)) FROM generate_series(1,768) g(i);","CREATE INDEX emb_hnsw ON embeddings USING hnsw(v vector_l2_ops) WITH(m=8,ef_construction=32);","CREATE INDEX emb_ivf ON embeddings USING ivfflat(v vector_l2_ops) WITH(lists=12);"]),('B',["DELETE FROM embeddings WHERE k%11=0;","UPDATE embeddings SET v=(SELECT array_agg(((k*19+j*23)%337-168)::real/17 ORDER BY j)::vector FROM generate_series(1,32) g(j)) WHERE k%13=0;","VACUUM (DISABLE_PAGE_SKIPPING) embeddings;"]),("C",["DELETE FROM embeddings WHERE k%192 BETWEEN 0 AND 39;","VACUUM (DISABLE_PAGE_SKIPPING) embeddings;"]),("D",["INSERT INTO embeddings SELECT i,(SELECT array_agg(((i*31+j*37)%349-174)::real/23 ORDER BY j)::vector FROM generate_series(1,32) g(j)) FROM generate_series(1001,1060) g(i);","CHECKPOINT;"])]
out=[]
for label,cmd in stages:
 sd=dest/label;sd.mkdir(exist_ok=True)
 q=cmd+["CHECKPOINT;",copy("SELECT 'heap' n,pg_relation_filepath('embeddings') path UNION ALL SELECT 'hnsw',pg_relation_filepath('emb_hnsw') UNION ALL SELECT 'ivf',pg_relation_filepath('emb_ivf')",sd/'paths.csv'),copy("SELECT ctid::text,k,encode(vector_send(v),'hex') wire FROM embeddings ORDER BY k",sd/'visible.csv')]
 for name,rel in [('hnsw','emb_hnsw'),('ivf','emb_ivf')]:q.append(copy(f"SELECT b,(page_header(get_raw_page('{rel}',b))).*,page_checksum(get_raw_page('{rel}',b),b) computed FROM generate_series(0,(pg_relation_size('{rel}')/8192-1)::int) g(b)",sd/(name+'-pages.csv')))
 q+=["SET enable_indexscan=off;","SET enable_bitmapscan=off;",copy("SELECT k,ctid::text,v <-> array_fill(1::real,ARRAY[32])::vector distance FROM embeddings ORDER BY v <-> array_fill(1::real,ARRAY[32])::vector,k LIMIT 32",sd/'query.csv'),"CHECKPOINT;"];sql(q,sd/'sql.log')
 fs=[]
 for a in csv.DictReader(open(sd/'paths.csv')):shutil.copyfile(cluster/a['path'],sd/(a['n']+'.bin'))
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);archive=f'{label}-{f.name}.gz';(fixture/archive).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
 out.append(dict(stage=label,files=fs))
shutil.rmtree(cluster);print(json.dumps(out,separators=(',',':')))
