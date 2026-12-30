import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for label,checks in [('checked',True),('unchecked',False)]:
 cluster=dest/f'throwaway-{label}';assert not cluster.exists();p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1']+(['--data-checksums'] if checks else []),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0,p.stdout[-2000:]
 def sql(cmds,log):
  p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
 def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
 for stage,cmd in [('A',["CREATE EXTENSION pageinspect;","CREATE TABLE probe(k bigint PRIMARY KEY,v text) WITH(fillfactor=70,autovacuum_enabled=false);","INSERT INTO probe SELECT i,repeat(md5(i::text),3+i%9) FROM generate_series(1,800) g(i);"]),('B',["UPDATE probe SET v=repeat(md5(k::text||'change'),(3+k%9)::int) WHERE k%3=0;","DELETE FROM probe WHERE k%17=0;","VACUUM (DISABLE_PAGE_SKIPPING) probe;"])]:
  sd=dest/f'{label}-{stage}';sd.mkdir(exist_ok=True);q=cmd+["CHECKPOINT;",copy("SELECT 'heap' n,pg_relation_filepath('probe') path UNION ALL SELECT 'index',pg_relation_filepath('probe_pkey')",sd/'paths.csv')]
  for fname,rel in [('heap','probe'),('index','probe_pkey')]:
   q.append(copy(f"SELECT b,(page_header(get_raw_page('{rel}',b))).*,page_checksum(get_raw_page('{rel}',b),b) computed FROM generate_series(0,(pg_relation_size('{rel}')/8192-1)::int) g(b)",sd/(fname+'-pages.csv')))
  q.append("CHECKPOINT;");sql(q,sd/'sql.log')
  for f in csv.DictReader(open(sd/'paths.csv')):shutil.copyfile(cluster/f['path'],sd/(f['n']+'.bin'))
  shutil.copyfile(cluster/'global/pg_control',sd/'control.bin');o=subprocess.run([str(bin/'pg_controldata'),str(cluster)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert o.returncode==0;(sd/'control.txt').write_bytes(o.stdout)
  fs=[]
  for f in sorted(sd.iterdir()):
   if f.suffix not in ('.bin','.csv','.txt'):continue
   b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);archive=f'{label}-{stage}-{f.name}.gz';(fixture/archive).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
  out.append(dict(stage=f'{label}-{stage}',checks=checks,files=fs))
 shutil.rmtree(cluster)
print(json.dumps(out,separators=(',',':')))
