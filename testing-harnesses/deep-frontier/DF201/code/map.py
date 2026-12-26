#!/usr/bin/env python3
"""map.py BIN STORE WORK : one damage per file class in a copy of STORE, then the supported way back:
`protect repair`, then `verify -deep`. One line per class: exit codes, number of issues, whether every file is byte for byte what it was."""
import hashlib,json,os,random,shutil,subprocess,sys,time
B,ST,W=sys.argv[1:4]; only=sys.argv[4:]
r=random.Random(7)
def files(d): return sorted(os.path.join(p,f) for p,_,fs in os.walk(os.path.join(ST,d)) for f in fs)
SKIP=('LOCK','segments.lock','visibility.ack','.zps')
classes={'format':[ST+'/FORMAT.json'],'journal':[ST+'/journal/visibility.log'],'txn key':[ST+'/journal/txn.key'],'snapshot':files('snapshots'),
 'open segment':files('segments'),'volume root':[f for f in files('volumes') if f.endswith('.zvr')],'tree root':files('filetrees'),
 'loose chunk':files('chunks'),'config':[ST+'/PROTECT.json'],'pack':[f for f in files('packs')+files('tiers') if f.endswith('.pack')]}
def digest(root): return {os.path.relpath(os.path.join(p,f),root):hashlib.sha256(open(os.path.join(p,f),'rb').read()).hexdigest() for p,_,fs in os.walk(root) for f in fs}
want={k:v for k,v in digest(ST).items() if not k.startswith(('protect/','tmp/')) and not k.endswith(SKIP) and 'namespace' not in k}
def run(*a):
    t=time.time(); p=subprocess.run([B,*a],capture_output=True,text=True,timeout=120); return p.returncode,p.stdout+p.stderr,time.time()-t
for c,fs in classes.items():
    if only and c not in only: continue
    if not fs: print(f'{c:14} none in this store'); continue
    for kind in ('sector','lost'):
        d=W+'/dmg'; shutil.rmtree(d,ignore_errors=True); shutil.copytree(ST,d,copy_function=shutil.copy2)
        f=max(fs,key=os.path.getsize); rel=os.path.relpath(f,ST); p=os.path.join(d,rel); n=os.path.getsize(p)
        if kind=='sector':
            at=(n//2)//512*512
            with open(p,'r+b') as h: h.seek(at); h.write(r.randbytes(min(512,n-at)))
        else: os.remove(p)
        v0,o0,_=run('verify','-deep','-store',d)
        rc,o,t=run('protect','repair','-store',d)
        v,o2,_=run('verify','-deep','-store',d)
        have=digest(d); bad=[k for k in want if have.get(k)!=want[k]]
        msg=next((l for l in reversed(o.strip().splitlines()) if 'zeros3:' in l),'')[-150:]
        print(f'{c:14}{kind:7} {n:9} B  verify {v0}  repair {rc} {t:5.2f}s  verify after {v}  files not as before {len(bad)}  {msg}')
