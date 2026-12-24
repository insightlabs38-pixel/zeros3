# wbench.py DIR NAME SRC PID: writes into DIR (empty). One JSON line.
import os,sys,time,json,random,subprocess,sqlite3,shutil,hashlib
root,name,src=sys.argv[1:4]; pid=int(sys.argv[4] or 0) if len(sys.argv)>4 else 0
only=set(sys.argv[5].split(',')) if len(sys.argv)>5 and sys.argv[5] else None
r={'arm':name}; os.chdir(root)
def cpu():
    if not pid: return 0
    f=open(f'/proc/{pid}/stat').read().rsplit(')',1)[1].split(); return (int(f[11])+int(f[12]))*10
def t(k,fn):
    if only and k not in only: return
    os.sync(); c=cpu(); a=time.perf_counter(); x=fn(); r[k]=round((time.perf_counter()-a)*1e3,1); r[k+'_cpu']=cpu()-c
    if x is not None: r[k+'_v']=x
def fsd(p='.'):
    fd=os.open(p,os.O_RDONLY); os.fsync(fd); os.close(fd)
def sh(c): 
    x=subprocess.run(c,shell=True,capture_output=True,text=True)
    if x.returncode: print(c,x.returncode,x.stderr[-400:],file=sys.stderr)
    return x.stdout.strip()[-60:]
def untar(): sh(f'tar -xf {src} -C .'); os.system('sync'); fsd()
def seqw():
    b=os.urandom(1<<20)
    with open('seq','wb',buffering=0) as f:
        for i in range(200): f.write(i.to_bytes(8,'big')+b[8:])
        os.fsync(f.fileno())
def rndw():
    g=random.Random(5); fd=os.open('seq',os.O_RDWR)
    for _ in range(5000): os.pwrite(fd,os.urandom(4096),g.randrange(200*256)*4096)
    os.fsync(fd); os.close(fd)
def small():
    b=os.urandom(3000)
    os.mkdir('small')
    for i in range(3000):
        with open(f'small/{i}','wb') as f: f.write(i.to_bytes(4,'big')+b)
    fsd('small')
def append():
    with open('log','ab',buffering=0) as f:
        for i in range(20000): f.write(b'%08d some log line of text that is around 80 bytes long for the test......\n'%i)
        os.fsync(f.fileno())
def fsyncs():
    L=[]
    with open('fs','wb',buffering=0) as f:
        for i in range(300):
            f.write(b'%0100d'%i); a=time.perf_counter(); os.fsync(f.fileno()); L.append(time.perf_counter()-a)
    L.sort(); r['fsync_p50us']=round(L[150]*1e6); r['fsync_p99us']=round(L[297]*1e6)
def sql():
    d=sqlite3.connect('t.db'); d.execute('pragma journal_mode=wal'); d.execute('create table t(a integer primary key,b)')
    for i in range(20):
        d.executemany('insert into t(b) values(?)',(('x%d'%j*20,) for j in range(5000))); d.commit()
    x=d.execute('select count(*),sum(length(b)) from t').fetchone(); d.close(); return x
def git():
    top=sorted(e for e in os.listdir('.') if os.path.isdir(e) and e!='small')[0]
    return sh(f'cd {top} && git init -q . && git -c core.fsync=none add -A && git -c user.name=a -c user.email=a@b commit -qm x && git status --porcelain | wc -l')
def cp(): return sh('cp seq seq2 && cmp seq seq2 && echo same')
def cpu8(): return sh('cp --reflink=auto seq seq3')
def ren():
    top=sorted(e for e in os.listdir('.') if os.path.isdir(e) and e!='small')[0]; os.rename(top,'moved'); os.rename('moved',top)
def rm(): sh('rm -rf small'); fsd()
def rmall(): sh('rm -rf *'); fsd()
for k,f in dict(untar=untar,git=git,rename=ren,seqw=seqw,rndw=rndw,cp=cp,cp2=cpu8,small=small,append=append,fsyncs=fsyncs,sql=sql,rm=rm,rmall=rmall).items(): t(k,f)
if pid:
    for l in open(f'/proc/{pid}/status'):
        if l.startswith('VmHWM'): r['rss_mb']=int(l.split()[1])//1024
print(json.dumps(r))
