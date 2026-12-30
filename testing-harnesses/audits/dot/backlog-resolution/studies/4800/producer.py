import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);cluster=base/'cluster';bin=base/'root/usr/lib/postgresql/17/bin';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
for codec in ('pglz','lz4'):
 sd=dest/codec;sd.mkdir(exist_ok=True);table='comp_'+codec;cmd=[f"CREATE TABLE {table}(k bigint NOT NULL,v text) WITH(autovacuum_enabled=false);",f"ALTER TABLE {table} ALTER COLUMN v SET COMPRESSION {codec};",f"INSERT INTO {table} SELECT i, CASE WHEN i<=8 THEN (SELECT string_agg(md5((i*100000+j)::text)||md5((i*100000+j)::text),'' ORDER BY j) FROM generate_series(1,240) g(j)) WHEN i<=12 THEN repeat(md5(i::text),500) WHEN i<=16 THEN (SELECT string_agg(md5((i*100000+j)::text),'' ORDER BY j) FROM generate_series(1,240) g(j)) WHEN i=17 THEN NULL ELSE 'small-'||i::text END FROM generate_series(1,18) g(i);","CHECKPOINT;"]
 cmd+=[copy(f"SELECT ctid::text,k,octet_length(v),md5(v),pg_column_compression(v) codec,pg_column_size(v) stored FROM {table} ORDER BY k",sd/'visible.csv'),copy(f"SELECT 'base' n,pg_relation_filepath('{table}') path,oid FROM pg_class WHERE oid='{table}'::regclass UNION ALL SELECT 'toast',pg_relation_filepath(reltoastrelid),reltoastrelid FROM pg_class WHERE oid='{table}'::regclass",sd/'paths.csv'),"CHECKPOINT;"]
 sql(cmd,sd/'sql.log');rows=[]
 for a in csv.DictReader(open(sd/'paths.csv')):shutil.copyfile(cluster/a['path'],sd/(a['n']+'.bin'))
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);name=f'{codec}-{f.name}.gz';(fixture/name).write_bytes(g);rows.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=name,gzipSHA=sha(g),gzipBytes=len(g)))
 out.append(dict(codec=codec,files=rows))
print(json.dumps(out,separators=(',',':')))
