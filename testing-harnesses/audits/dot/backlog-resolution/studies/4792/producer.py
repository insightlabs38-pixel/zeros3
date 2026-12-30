import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil,os
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);cluster=base/'cluster';bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
if not cluster.exists():
 subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','--data-checksums','-A','trust','-L',str(share)],check=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(query,path):return f"COPY ({query}) TO '{path}' WITH (FORMAT csv,HEADER true);"
setup=["CREATE EXTENSION IF NOT EXISTS pageinspect;","CREATE TABLE fixture(k bigint NOT NULL, grp integer NOT NULL, s smallint, b boolean, label text) WITH(fillfactor=65,autovacuum_enabled=false);","INSERT INTO fixture SELECT i,i%17,CASE WHEN i%7=0 THEN NULL ELSE (i%30000)::smallint END,CASE WHEN i%11=0 THEN NULL ELSE i%2=0 END,CASE WHEN i%13=0 THEN NULL ELSE repeat(md5(i::text),1+(i%5)::int) END FROM generate_series(1,8000) g(i);","CREATE UNIQUE INDEX fixture_idx ON fixture(k);","CREATE INDEX fixture_grp ON fixture(grp);","CREATE TABLE toast_probe(k bigint NOT NULL,v text) WITH(autovacuum_enabled=false);","ALTER TABLE toast_probe ALTER COLUMN v SET STORAGE EXTERNAL;","INSERT INTO toast_probe SELECT i,CASE WHEN i%7=0 THEN NULL ELSE (SELECT string_agg(md5(i::text||':'||j::text),'' ORDER BY j) FROM generate_series(1,300) g(j)) END FROM generate_series(1,32) g(i);"]
updates=["UPDATE fixture SET label=repeat(md5(k::text||':edit'),1+(k%5)::int) WHERE k%7=0;","DELETE FROM fixture WHERE k%11=0;","INSERT INTO fixture SELECT i,i%17,(i%100)::smallint,i%2=0,repeat(md5(i::text),2) FROM generate_series(8001,8200) g(i);","UPDATE toast_probe SET v=(SELECT string_agg(md5('edited:'||j::text),'' ORDER BY j) FROM generate_series(1,400) g(j)) WHERE k=3;","DELETE FROM toast_probe WHERE k=5;"]
for stage,cmd in [('A',setup),('B',updates),('C',["VACUUM (ANALYZE,DISABLE_PAGE_SKIPPING) fixture;","VACUUM (ANALYZE,DISABLE_PAGE_SKIPPING) toast_probe;"])]:
 sd=dest/stage;sd.mkdir(exist_ok=True);q=list(cmd);q+=["SELECT count(*) FROM fixture;","SELECT count(*) FROM toast_probe;","CHECKPOINT;"]
 q+=[copy("SELECT 'heap' n,pg_relation_filepath('fixture') path UNION ALL SELECT 'idx',pg_relation_filepath('fixture_idx') UNION ALL SELECT 'grp_idx',pg_relation_filepath('fixture_grp') UNION ALL SELECT 'toast_base',pg_relation_filepath('toast_probe') UNION ALL SELECT 'toast_heap',pg_relation_filepath(reltoastrelid) FROM pg_class WHERE oid='toast_probe'::regclass UNION ALL SELECT 'toast_idx',pg_relation_filepath(i.indexrelid) FROM pg_class c JOIN pg_index i ON i.indrelid=c.reltoastrelid WHERE c.oid='toast_probe'::regclass",sd/'paths.csv'),copy("SELECT ctid::text,k,grp,s,b,label FROM fixture ORDER BY k",sd/'visible.csv'),copy("SELECT ctid::text,k,octet_length(v),md5(v) FROM toast_probe ORDER BY k",sd/'toast-visible.csv')]
 for label,rel in [('heap','fixture'),('idx','fixture_idx'),('grp_idx','fixture_grp'),('toast_base','toast_probe')]:
  q.append(copy(f"SELECT b, (page_header(get_raw_page('{rel}',b))).*, page_checksum(get_raw_page('{rel}',b),b) computed FROM generate_series(0,(pg_relation_size('{rel}')/8192-1)::int) g(b)",sd/(label+'-pages.csv')))
 q.append(copy("SELECT b,lp,lp_off,lp_flags,lp_len,t_xmin,t_xmax,t_field3,t_ctid::text,t_infomask2,t_infomask,t_hoff,t_bits,md5(t_data) raw_md5 FROM generate_series(0,(pg_relation_size('fixture')/8192-1)::int) g(b) CROSS JOIN LATERAL heap_page_items(get_raw_page('fixture',b))",sd/'heap-items.csv'))
 for label,rel in [('idx','fixture_idx'),('grp_idx','fixture_grp')]:
  q.append(copy(f"SELECT b,(bt_page_stats('{rel}',b)).* FROM generate_series(1,(pg_relation_size('{rel}')/8192-1)::int) g(b)",sd/(label+'-stats.csv')))
  q.append(copy(f"SELECT b,itemoffset,ctid::text,itemlen,nulls,vars,data,dead,htid::text,tids::text FROM generate_series(1,(pg_relation_size('{rel}')/8192-1)::int) g(b) CROSS JOIN LATERAL bt_page_items('{rel}',b)",sd/(label+'-items.csv')))
 q.append("CHECKPOINT;");sql(q,sd/'sql.log');rows=[]
 for a in csv.DictReader(open(sd/'paths.csv')):
  p=cluster/a['path'];assert p.is_file(),p
  for fork in ('','_fsm','_vm','_init'):
   f=pathlib.Path(str(p)+fork)
   if f.is_file():shutil.copyfile(f,sd/(a['n']+fork+'.bin'))
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);name=f'{stage}-{f.name}.gz';(fixture/name).write_bytes(g);rows.append(dict(file=f.name,sourceBytes=len(b),sourceSHA=sha(b),archive=name,gzipBytes=len(g),gzipSHA=sha(g)))
 out.append(dict(stage=stage,files=rows))
print(json.dumps(out,separators=(',',':')))
