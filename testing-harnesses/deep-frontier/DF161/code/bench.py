# bench.py MOUNTDIR NAME PID: client-side workloads; prints one JSON line. Reads are of whatever tree is there.
import os,sys,time,json,random,subprocess,hashlib,resource
root,name,pid=sys.argv[1],sys.argv[2],int(sys.argv[3]) if len(sys.argv)>3 else 0
only=set(sys.argv[4].split(',')) if len(sys.argv)>4 else None
r={'arm':name}
def cpu():
    if not pid: return 0
    f=open(f'/proc/{pid}/stat').read().rsplit(')',1)[1].split(); return (int(f[11])+int(f[12]))*10
def t(k,fn):
    if only and k not in only: return
    subprocess.run(['sync']); open('/proc/sys/vm/drop_caches','w').write('3')
    c=cpu(); a=time.perf_counter(); x=fn(); r[k]=round((time.perf_counter()-a)*1e3,1); r[k+'_cpu']=cpu()-c
    if x is not None: r[k+'_v']=x
def walk():
    n=0;st=[root]
    while st:
        with os.scandir(st.pop()) as it:
            for e in it:
                n+=1; e.stat(follow_symlinks=False)
                if e.is_dir(follow_symlinks=False): st.append(e.path)
    return n
def allread():
    h=hashlib.blake2b(digest_size=8); 
    for d,ds,fs in os.walk(root):
        ds.sort()
        for f in sorted(fs):
            p=os.path.join(d,f)
            if not os.path.islink(p): h.update(open(p,'rb').read())
    return h.hexdigest()
def par(): return subprocess.run(f"find {root} -type f -print0 | sort -z | xargs -0 -P4 -n64 cat | wc -c",shell=True,capture_output=True,text=True).stdout.strip()
big=max((os.path.join(d,f) for d,_,fs in os.walk(root) for f in fs if not os.path.islink(os.path.join(d,f))),key=os.path.getsize)
def seq():
    with open(big,'rb',buffering=0) as f:
        n=0; b=bytearray(1<<20)
        while k:=f.readinto(b): n+=k
    return n
def rnd():
    g=random.Random(7); fd=os.open(big,os.O_RDONLY); n=os.fstat(fd).st_size; L=[]
    h=hashlib.blake2b(digest_size=8)
    for _ in range(4000):
        o=g.randrange(n//4096)*4096; a=time.perf_counter(); h.update(os.pread(fd,4096,o)); L.append(time.perf_counter()-a)
    os.close(fd); L.sort(); r['rnd_p50us']=round(L[2000]*1e6); r['rnd_p99us']=round(L[3960]*1e6); return h.hexdigest()
t('walk',walk); t('walk2',walk); t('read1',allread); t('read4',par); t('seq',seq); t('rnd',rnd)
r['big']=os.path.getsize(big)
if pid:
    for l in open(f'/proc/{pid}/status'):
        if l.startswith('VmHWM'): r['rss_mb']=int(l.split()[1])//1024
print(json.dumps(r),flush=True)
