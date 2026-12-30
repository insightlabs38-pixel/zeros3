import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();cluster=dest/'throwaway';assert not cluster.exists()
p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1','--data-checksums'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
sql(["CREATE EXTENSION vector;"],dest/'setup.log');out=[]

rel='fragmented_sparse'
def expr(n,seed):
 return f"(SELECT ('{{'||string_agg(((j*61001+{seed})%999999937+1)::text||':'||((CASE WHEN j%2=0 THEN -1 ELSE 1 END)*((j*37+{seed})%101+1)*0.0625)::text,',' ORDER BY ((j*61001+{seed})%999999937+1))||'}}/1000000000')::sparsevec FROM generate_series(1,{n}) g(j))"
# Multiple independently allocated values, followed by real edits, vacuum
# and reinsertions. Rows are selected explicitly by SQL; no MVCC inference.
ns=[251,499,777,1003,1997,2501,4093,4999,8191,10000]
cmd=[f"CREATE TABLE {rel}(k bigint NOT NULL,v sparsevec) WITH(autovacuum_enabled=false);"]+[f"INSERT INTO {rel} VALUES ({i+1},{expr(n,i+17)});" for i,n in enumerate(ns)]
sql(cmd,dest/'initial.log')
for stage in ['a','b','c']:
 sd=dest/stage;sd.mkdir(exist_ok=True)
 if stage=='b':
  sql([f"UPDATE {rel} SET v={expr(3701,701)} WHERE k=2;",f"UPDATE {rel} SET v={expr(1901,702)} WHERE k=7;",f"DELETE FROM {rel} WHERE k IN (3,5,8);",f"INSERT INTO {rel} VALUES (12,{expr(6029,710)});","VACUUM "+rel+";"],sd/'mutation.log')
 if stage=='c':
  sql([f"UPDATE {rel} SET v={expr(9511,720)} WHERE k=4;",f"DELETE FROM {rel} WHERE k IN (2,9);",f"INSERT INTO {rel} VALUES (14,{expr(3533,721)});",f"INSERT INTO {rel} VALUES (15,{expr(5201,722)});","VACUUM "+rel+";"],sd/'mutation.log')
 cmd=["CHECKPOINT;",copy(f"SELECT ctid::text,k,encode(sparsevec_send(v),'hex') wire,pg_column_size(v) size,pg_column_compression(v) compression FROM {rel} ORDER BY k",sd/'oracle.csv'),copy(f"SELECT 'base' n,pg_relation_filepath('{rel}') path,oid FROM pg_class WHERE oid='{rel}'::regclass UNION ALL SELECT 'toast',pg_relation_filepath(reltoastrelid),reltoastrelid FROM pg_class WHERE oid='{rel}'::regclass",sd/'paths.csv'),"CHECKPOINT;"];sql(cmd,sd/'sql.log')
 fs=[]
 for a in csv.DictReader(open(sd/'paths.csv')):
  path=cluster/a['path'];assert path.is_file();shutil.copyfile(path,sd/(a['n']+'.bin'))
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);archive=f'{stage}-{f.name}.gz';(fixture/archive).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
 out.append(dict(stage=stage,files=fs))
shutil.rmtree(cluster);print(json.dumps(out,separators=(',',':')))
