import pathlib,sys,subprocess,json,hashlib,gzip,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for label,checks,seg in [('checksummed',True,1),('plain',False,8)]:
 cluster=dest/f'throwaway-{label}';assert not cluster.exists()
 args=[str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),f'--wal-segsize={seg}']+(['--data-checksums'] if checks else [])
 p=subprocess.run(args,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0,p.stdout[-2000:]
 for stage,commands in [('initial',[]),('checkpoint',["CREATE TABLE demo(k bigint,v text);","INSERT INTO demo SELECT i,md5(i::text) FROM generate_series(1,500) g(i);","CHECKPOINT;"])]:
  sd=dest/f'{label}-{stage}';sd.mkdir(exist_ok=True)
  if commands:
   p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(commands)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0 and b'ERROR:' not in p.stdout,p.stdout[-2000:]
  c=(cluster/'global/pg_control').read_bytes();assert len(c)==8192
  o=subprocess.run([str(bin/'pg_controldata'),str(cluster)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert o.returncode==0 and b'WARNING' not in o.stdout
  fs=[]
  for name,b in [('control.bin',c),('oracle.txt',o.stdout)]:
   (sd/name).write_bytes(b);g=gzip.compress(b,mtime=0,compresslevel=4);archive=f'{label}-{stage}-{name}.gz';(fixture/archive).write_bytes(g);assert gzip.decompress(g)==b;fs.append(dict(file=name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
  out.append(dict(stage=f'{label}-{stage}',files=fs))
 # Neither throwaway instance is retained or ever network accessible.
 shutil.rmtree(cluster)
print(json.dumps(out,separators=(',',':')))
