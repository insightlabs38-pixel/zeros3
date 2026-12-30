import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();cluster=dest/'throwaway';assert not cluster.exists()
p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1','--data-checksums'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
sql(["CREATE EXTENSION vector;"],dest/'setup.log');out=[]
for typ,dims in [('vector',[3,512,4096,16000]),('halfvec',[8,512,8192,16000]),('sparsevec',[0,100,1000,5000])]:
 sd=dest/typ;sd.mkdir(exist_ok=True);rel='large_'+typ;cmd=[f"CREATE TABLE {rel}(k bigint NOT NULL,v {typ}) WITH(autovacuum_enabled=false);"]
 for i,dim in enumerate(dims):
  if typ=='sparsevec':
   val="'{}/1000000000'::sparsevec" if dim==0 else f"(SELECT ('{{'||string_agg((j*100001)::text||':'||((j%19+1)*0.125)::text,',' ORDER BY j)||'}}/1000000000')::sparsevec FROM generate_series(1,{dim}) g(j))"
  else:val=f"(SELECT array_agg(((j*17)%333-166)::real/19 ORDER BY j)::{typ} FROM generate_series(1,{dim}) g(j))"
  cmd.append(f"INSERT INTO {rel} VALUES ({i+1},{val});")
 cmd+= [f"INSERT INTO {rel} VALUES (5,NULL);","CHECKPOINT;",copy(f"SELECT ctid::text,k,CASE WHEN v IS NULL THEN '-' ELSE encode({typ}_send(v),'hex') END wire,pg_column_size(v) size,pg_column_compression(v) compression FROM {rel} ORDER BY k",sd/'oracle.csv'),copy(f"SELECT 'base' n,pg_relation_filepath('{rel}') path,oid FROM pg_class WHERE oid='{rel}'::regclass UNION ALL SELECT 'toast',pg_relation_filepath(reltoastrelid),reltoastrelid FROM pg_class WHERE oid='{rel}'::regclass",sd/'paths.csv'),"CHECKPOINT;"];sql(cmd,sd/'sql.log')
 fs=[]
 for a in csv.DictReader(open(sd/'paths.csv')):
  path=cluster/a['path'];assert path.is_file();shutil.copyfile(path,sd/(a['n']+'.bin'))
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);archive=f'{typ}-{f.name}.gz';(fixture/archive).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
 out.append(dict(stage=typ,files=fs))
shutil.rmtree(cluster);print(json.dumps(out,separators=(',',':')))
