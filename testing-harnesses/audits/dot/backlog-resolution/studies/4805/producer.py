import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);cluster=base/'cluster';bin=base/'root/usr/lib/postgresql/17/bin';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
stages=[('A',["CREATE EXTENSION IF NOT EXISTS pg_visibility;","CREATE TABLE vm_probe(k bigint NOT NULL,v text) WITH(fillfactor=80,autovacuum_enabled=false);","INSERT INTO vm_probe SELECT i,repeat(md5(i::text),9) FROM generate_series(1,10000) g(i);"]),('B',["VACUUM (FREEZE,DISABLE_PAGE_SKIPPING) vm_probe;"]),('C',["UPDATE vm_probe SET v=repeat(md5(k::text||'changed'),9) WHERE k%29=0;","DELETE FROM vm_probe WHERE k%47=0;","INSERT INTO vm_probe SELECT i,repeat(md5(i::text),9) FROM generate_series(10001,10100) g(i);"]),('D',["VACUUM (DISABLE_PAGE_SKIPPING) vm_probe;"])]
for label,cmd in stages:
 sd=dest/label;sd.mkdir(exist_ok=True)
 q=cmd+["CHECKPOINT;",copy("SELECT * FROM pg_visibility('vm_probe') ORDER BY blkno",sd/'visibility.csv'),copy("SELECT pg_relation_filepath('vm_probe') path,pg_relation_size('vm_probe') heap,pg_relation_size('vm_probe','vm') vm",sd/'paths.csv'),"CHECKPOINT;"]
 sql(q,sd/'sql.log');a=next(csv.DictReader(open(sd/'paths.csv')));path=cluster/a['path'];vm=pathlib.Path(str(path)+'_vm');assert int(a['heap'])==path.stat().st_size;assert int(a['vm'])==(vm.stat().st_size if vm.exists() else 0)
 if vm.exists():shutil.copyfile(vm,sd/'vm.bin')
 else:(sd/'vm.bin').write_bytes(b'')
 # Retain exact heap header flags in a small independently sourced record,
 # rather than copying unneeded multimegabyte heap body.
 with path.open('rb') as f:
  h=bytearray()
  while p:=f.read(8192):
   assert len(p)==8192;h+=p[:24]
 (sd/'headers.bin').write_bytes(h)
 fs=[]
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);name=f'{label}-{f.name}.gz';(fixture/name).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=name,gzipSHA=sha(g)))
 out.append(dict(stage=label,files=fs))
print(json.dumps(out,separators=(',',':')))
