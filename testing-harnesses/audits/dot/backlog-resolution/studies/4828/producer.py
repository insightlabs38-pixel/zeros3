import pathlib,sys,subprocess,json,hashlib,gzip,csv,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
cluster=dest/'throwaway';assert not cluster.exists();p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1','--data-checksums'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0,p.stdout[-2000:]
def sql(cmds,log):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmds)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);log.write_bytes(p.stdout);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
def copy(q,p):return f"COPY ({q}) TO '{p}' WITH(FORMAT csv,HEADER true);"
for label,cmd in [('A',[]),('B',["VACUUM FULL pg_class;","REINDEX TABLE pg_class;"]),('C',["VACUUM FULL pg_database;","REINDEX TABLE pg_database;"])]:
 sd=dest/label;sd.mkdir(exist_ok=True)
 sql(cmd+["CHECKPOINT;",copy("SELECT oid,relname,relisshared,pg_relation_filenode(oid) filenode,pg_relation_filepath(oid) filepath FROM pg_class WHERE relfilenode=0 AND pg_relation_filenode(oid) IS NOT NULL ORDER BY oid",sd/'mapped.csv'),copy("SELECT oid,datname FROM pg_database WHERE datname=current_database()",sd/'database.csv'),"CHECKPOINT;"],sd/'sql.log')
 n=next(csv.DictReader(open(sd/'database.csv')))['oid']
 for name,path in [('global',cluster/'global/pg_filenode.map'),('local',cluster/'base'/n/'pg_filenode.map'),('control',cluster/'global/pg_control')]:shutil.copyfile(path,sd/(name+'.bin'))
 for r in csv.DictReader(open(sd/'mapped.csv')):
  if r['relname'] not in ('pg_class','pg_class_oid_index','pg_database','pg_database_oid_index'):continue
  path=cluster/r['filepath'];assert path.is_file();shutil.copyfile(path,sd/(r['relname']+'.bin'))
 fs=[]
 for f in sorted(sd.iterdir()):
  if f.suffix not in ('.bin','.csv'):continue
  b=f.read_bytes();g=gzip.compress(b,mtime=0,compresslevel=4);name=f'{label}-{f.name}.gz';(fixture/name).write_bytes(g);fs.append(dict(file=f.name,sourceSHA=sha(b),sourceBytes=len(b),archive=name,gzipSHA=sha(g)))
 out.append(dict(stage=label,files=fs))
shutil.rmtree(cluster)
print(json.dumps(out,separators=(',',':')))
