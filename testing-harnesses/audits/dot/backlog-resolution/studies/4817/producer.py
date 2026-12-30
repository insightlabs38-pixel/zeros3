import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);cluster=base/'cluster';bin=base/'root/usr/lib/postgresql/17/bin';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
groups=[('wide-edited','vm_wide',["CREATE EXTENSION IF NOT EXISTS pg_freespacemap;"]),('wide-vacuum','vm_wide',["VACUUM (DISABLE_PAGE_SKIPPING) vm_wide;"]),('mixed-small','vm_probe',[]),('ledger','ledger_probe',[]),('missing','fsm_new',["CREATE TABLE fsm_new(k bigint);","INSERT INTO fsm_new VALUES (1),(2),(3);"])]
for label,rel,cmd in groups:
 sd=dest/label;sd.mkdir(exist_ok=True)
 q=cmd+["CHECKPOINT;",copy(f"SELECT * FROM pg_freespace('{rel}') ORDER BY blkno",sd/'free.csv'),copy(f"SELECT pg_relation_filepath('{rel}') path,pg_relation_size('{rel}') heap,pg_relation_size('{rel}','fsm') fsm",sd/'paths.csv'),"CHECKPOINT;"]
 sql(q,sd/'sql.log');a=next(csv.DictReader(open(sd/'paths.csv')));f=pathlib.Path(str(cluster/a['path'])+'_fsm')
 if f.exists():shutil.copyfile(f,sd/'fsm.bin')
 else:(sd/'fsm.bin').write_bytes(b'')
 assert int(a['fsm'])==(sd/'fsm.bin').stat().st_size
 fs=[]
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);name=f'{label}-{f.name}.gz';(fixture/name).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=name,gzipSHA=sha(g)))
 out.append(dict(stage=label,files=fs))
print(json.dumps(out,separators=(',',':')))
