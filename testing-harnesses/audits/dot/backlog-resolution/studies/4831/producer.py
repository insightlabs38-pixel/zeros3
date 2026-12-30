import pathlib,sys,subprocess,json,hashlib,gzip,re,shutil
base=pathlib.Path(sys.argv[1]).resolve();dest=pathlib.Path(sys.argv[2]).resolve();dest.mkdir(parents=True,exist_ok=True);bin=base/'root/usr/lib/postgresql/17/bin';share=base/'root/usr/share/postgresql/17';fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();cluster=dest/'throwaway';assert not cluster.exists()
p=subprocess.run([str(bin/'initdb'),'-D',str(cluster),'--no-locale','--encoding=UTF8','-A','trust','-L',str(share),'--wal-segsize=1','--data-checksums'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0,p.stdout[-2000:]
with (cluster/"postgresql.conf").open("a") as f:f.write("\nwal_keep_size = 32MB\n")
def sql(cmd):
 p=subprocess.run([str(bin/'postgres'),'--single','-D',str(cluster),'postgres'],input=('\n'.join(cmd)+'\n').encode(),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert p.returncode==0 and b'ERROR:' not in p.stdout and b'FATAL:' not in p.stdout,p.stdout[-3000:]
sql(["CREATE TABLE wal_demo(k bigint PRIMARY KEY,v text);","ALTER TABLE wal_demo ALTER COLUMN v SET STORAGE EXTERNAL;","INSERT INTO wal_demo SELECT i,(SELECT string_agg(md5((i*1000+j)::text),'' ORDER BY j) FROM generate_series(1,290) g(j)) FROM generate_series(1,90) g(i);","CHECKPOINT;","SELECT pg_switch_wal();","UPDATE wal_demo SET v=v||repeat(md5(k::text),50) WHERE k%3=0;","CHECKPOINT;","SELECT pg_switch_wal();","DELETE FROM wal_demo WHERE k%11=0;","CHECKPOINT;"])
o=subprocess.run([str(bin/'pg_controldata'),str(cluster)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT);assert o.returncode==0
s=o.stdout.decode();name=re.search(r"Latest checkpoint's REDO WAL file:\s+([0-9A-F]{24})",s).group(1);tli=int(name[:8],16);log=int(name[8:16],16);seg=int(name[16:],16);num=log*4096+seg
files=[]
def save(name,b):
 (dest/name).write_bytes(b);g=gzip.compress(b,mtime=0,compresslevel=4);archive=name+'.gz';(fixture/archive).write_bytes(g);files.append(dict(file=name,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(g)))
save('control.bin',(cluster/'global/pg_control').read_bytes());save('control.txt',o.stdout)
segments=[]
for n in range(max(0,num-2),num+1):
 name=f'{tli:08X}{n//4096:08X}{n%4096:08X}';path=cluster/'pg_wal'/name
 if not path.is_file():continue
 p=path.read_bytes();assert len(p)==1048576;save(name+'.bin',p)
 d=subprocess.run([str(bin/'pg_waldump'),'-p',str(cluster/'pg_wal'),name,name],stdout=subprocess.PIPE,stderr=subprocess.PIPE);save(name+'.dump',d.stdout);save(name+'.stderr',d.stderr);segments.append(dict(segment=name,dumpExit=d.returncode))
assert len(segments)>=2;shutil.rmtree(cluster)
print(json.dumps(dict(files=files,segments=segments),separators=(',',':')))
