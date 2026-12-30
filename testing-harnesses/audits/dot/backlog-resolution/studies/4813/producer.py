import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);cluster=base/'cluster';bin=base/'root/usr/lib/postgresql/17/bin';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
insert="INSERT INTO ledger_probe SELECT i,1700000000+i*15,(i*31337)%5000, jsonb_build_object('kind',i%19,'tag',md5(i::text),'payload',repeat(md5((i*2971)::text),1+i%37)) FROM generate_series({lo},{hi}) g(i);"
stages=[('H0',["CREATE TABLE ledger_probe(k bigint PRIMARY KEY,ts bigint,amount int,event jsonb) WITH(fillfactor=85,autovacuum_enabled=false);",insert.format(lo=1,hi=2500),"CREATE INDEX ledger_probe_amt ON ledger_probe(amount,ts);"]),('H1',[insert.format(lo=2501,hi=3100),"UPDATE ledger_probe SET event=event||jsonb_build_object('reviewed',true) WHERE k%13=0;"]),('H2',["UPDATE ledger_probe SET amount=amount+31,event=event||jsonb_build_object('revision',2,'tag',md5((k*17)::text)) WHERE k%3=0;","DELETE FROM ledger_probe WHERE k%17=0;",insert.format(lo=3101,hi=3420)]),('H3',["VACUUM (ANALYZE,DISABLE_PAGE_SKIPPING) ledger_probe;"])]
for label,cmd in stages:
 sd=dest/label;sd.mkdir(exist_ok=True)
 q=cmd+["CHECKPOINT;",copy("SELECT 'heap' n,pg_relation_filepath('ledger_probe') path UNION ALL SELECT 'pkey',pg_relation_filepath('ledger_probe_pkey') UNION ALL SELECT 'amount_index',pg_relation_filepath('ledger_probe_amt') UNION ALL SELECT 'toast',pg_relation_filepath(reltoastrelid) FROM pg_class WHERE oid='ledger_probe'::regclass",sd/'paths.csv'),copy("SELECT count(*) n,sum(amount) total,min(k) min,max(k) max FROM ledger_probe",sd/'sql-summary.csv'),"CHECKPOINT;"]
 sql(q,sd/'sql.log')
 for a in csv.DictReader(open(sd/'paths.csv')):
  p=cluster/a['path'];
  for fork in ('','_vm','_fsm'):
   f=pathlib.Path(str(p)+fork)
   if f.is_file():shutil.copyfile(f,sd/(a['n']+fork+'.bin'))
 fs=[]
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);name=f'{label}-{f.name}.gz';(fixture/name).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=name,gzipSHA=sha(g)))
 out.append(dict(stage=label,files=fs))
print(json.dumps(out,separators=(',',':')))
