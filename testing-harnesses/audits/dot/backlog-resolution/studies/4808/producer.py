import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);cluster=base/'cluster';bin=base/'root/usr/lib/postgresql/17/bin';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
# Actual multi-page VM boundary without expensive WAL generation; source scope
# is an owned unlogged fixture, not a database recovery image.
stages=[('M',["CREATE UNLOGGED TABLE vm_wide(k bigint NOT NULL,v text) WITH(fillfactor=10,autovacuum_enabled=false);","ALTER TABLE vm_wide ALTER COLUMN v SET STORAGE PLAIN;","INSERT INTO vm_wide SELECT i,repeat(md5(i::text),34) FROM generate_series(1,32800) g(i);","VACUUM (FREEZE,DISABLE_PAGE_SKIPPING) vm_wide;"]),('N',["UPDATE vm_wide SET v=repeat(md5(k::text||'edited'),34) WHERE k BETWEEN 32660 AND 32686;","DELETE FROM vm_wide WHERE k BETWEEN 32690 AND 32704;"])]
for label,cmd in stages:
 sd=dest/label;sd.mkdir(exist_ok=True);q=cmd+["CHECKPOINT;",copy("SELECT * FROM pg_visibility('vm_wide') ORDER BY blkno",sd/'visibility.csv'),copy("SELECT pg_relation_filepath('vm_wide') path,pg_relation_size('vm_wide') heap,pg_relation_size('vm_wide','vm') vm",sd/'paths.csv'),"CHECKPOINT;"];sql(q,sd/'sql.log');a=next(csv.DictReader(open(sd/'paths.csv')));path=cluster/a['path'];vm=pathlib.Path(str(path)+'_vm');assert int(a['heap'])==path.stat().st_size and int(a['vm'])==vm.stat().st_size and vm.stat().st_size>=16384
 shutil.copyfile(vm,sd/'vm.bin')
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
