#!/usr/bin/env python3
"""recover.py ZEROS3 PAR2 ARCHIVE WORK N : what brings ARCHIVE back. Damage of several kinds, N seeds each, to the archive alone (its redundancy
is stored apart): by a recovery file with 2 and 4 columns, by par2 with at most the same bytes (one file, blocks of 4 KiB), by a second copy that is damaged the same way elsewhere."""
import filecmp,os,random,resource,shutil,subprocess,sys,time
Z,P,A,W,N=sys.argv[1:5]+[int(sys.argv[5])]; size=os.path.getsize(A); shutil.rmtree(W,ignore_errors=True); os.makedirs(W)
def run(*a,cwd=W):
    r0=resource.getrusage(resource.RUSAGE_CHILDREN); t=time.time(); c=subprocess.run(a,cwd=cwd,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode
    r=resource.getrusage(resource.RUSAGE_CHILDREN); return c,time.time()-t,r.ru_utime+r.ru_stime-r0.ru_utime-r0.ru_stime
shutil.copy(A,W+'/a'); red={}
for m in(2,4):
    c,t,cpu=run(Z,'archive','protect','-m',str(m),'-no-tool','-out',f'r{m}.zps','a'); assert c==0; b=os.path.getsize(f'{W}/r{m}.zps'); red[m]=b
    print(f'recovery file, m={m}: {b/size:.3f} of the archive, {t:.2f} s, {cpu:.2f} s CPU (with its verification)')
for m in(2,4):
    pct=red[m]*100/size; os.makedirs(f'{W}/p{m}'); shutil.copy(A,f'{W}/p{m}/a')
    for r in range(int(pct),0,-1): # the most that takes no more bytes
        for f in os.listdir(f'{W}/p{m}'):
            if f!='a': os.remove(f'{W}/p{m}/{f}')
        c,t,cpu=run(P,'c','-q','-n1','-s4096' if size<120<<20 else '-b30000',f'-r{r}','a.par2','a',cwd=f'{W}/p{m}'); b=sum(os.path.getsize(f'{W}/p{m}/{f}') for f in os.listdir(f'{W}/p{m}') if f!='a')
        if c==0 and b<=red[m]: break
    print(f'par2 -r{r}: {b/size:.3f} of the archive, {t:.2f} s, {cpu:.2f} s CPU')
def sectors(n): return lambda r:[(r.randrange(size//4096)*4096,4096) for _ in range(n)]
def runs(n,l): return lambda r:[(r.randrange(max(1,size-l)),l) for _ in range(n)]
kinds={'1 sector':sectors(1),'10 sectors':sectors(10),'40 sectors':sectors(40),'1 run of 64 KiB':runs(1,65536),'1 run of 5%':runs(1,size//20),'1 run of 11%':runs(1,size*11//100),'3 runs of 1%':runs(3,size//100),'last 5% cut off':None}
def hurt(path,k,r):
    if kinds[k] is None: os.truncate(path,size-size//20); return
    with open(path,'r+b') as f:
        for at,n in kinds[k](r): f.seek(at); f.write(r.randbytes(min(n,size-at)))
print(f'{"":18}{"file, m=2":>12}{"file, m=4":>12}{"par2, same":>12}{"par2, same":>12}{"two copies":>12}   whole again, of {N}')
for k in kinds:
    ok=[0]*5
    for s in range(N):
        r=random.Random(s*7919+len(k)); shutil.copy(A,W+'/x'); hurt(W+'/x',k,r)
        for i,m in enumerate((2,4)):
            if os.path.exists(W+'/o'): os.remove(W+'/o')
            ok[i]+=run(Z,'archive','repair','-out','o','x',f'r{m}.zps')[0]==0 and filecmp.cmp(W+'/o',A,False)
            shutil.copy(W+'/x',f'{W}/p{m}/a'); ok[2+i]+=run(P,'r','-q','a.par2',cwd=f'{W}/p{m}')[0]==0 and filecmp.cmp(f'{W}/p{m}/a',A,False)
            for f in os.listdir(f'{W}/p{m}'):
                if f.startswith('a.') and f[2:].isdigit(): os.remove(f'{W}/p{m}/{f}')
        shutil.copy(A,W+'/y'); hurt(W+'/y',k,r)
        if os.path.exists(W+'/o'): os.remove(W+'/o')
        ok[4]+=run(Z,'archive','repair','-out','o','x','y')[0]==0 and filecmp.cmp(W+'/o',A,False)
    print(f'{k:18}'+''.join(f'{o:12}' for o in ok),flush=True)
