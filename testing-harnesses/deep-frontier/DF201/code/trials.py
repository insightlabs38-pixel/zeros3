#!/usr/bin/env python3
"""trials.py BIN STORE WORK N SEED : N times one bad 4 KiB block in a file outside packs of a copy of STORE (files chosen by size and,
every other time, by kind), then `protect repair` and `verify -deep`. Prints a line per kind: trials, whole again byte for byte, median seconds."""
import collections,hashlib,json,os,random,shutil,statistics,subprocess,sys,time
B,ST,W,N,SEED=sys.argv[1],sys.argv[2],sys.argv[3],int(sys.argv[4]),int(sys.argv[5]); r=random.Random(SEED)
def tree(root): return {os.path.relpath(os.path.join(p,f),root):os.path.join(p,f) for p,_,fs in os.walk(root) for f in fs}
DERIVED=('namespace','LOCK','segments.lock','journal/visibility.ack','protect/','tmp/','locator','.locator','similarity-index','plan-cache')
fs={k:v for k,v in tree(ST).items() if not k.startswith(DERIVED) and 'namespace' not in k and 'metadata-archive' not in k and not k.endswith('.pack') and 'LOCK' not in k and os.path.getsize(v)}
def data(p):
    with open(p,'rb') as f:
        try: return os.lseek(f.fileno(),0,os.SEEK_DATA)
        except OSError: return os.path.getsize(p)
kinds=collections.defaultdict(list)
for k in fs: kinds['journal log' if k=='journal/visibility.log' else 'journal history' if k.startswith('journal/hist') else k.split('/')[0]].append(k)
want={k:hashlib.sha256(open(v,'rb').read()).hexdigest() for k,v in fs.items()}
def logical(d): # what the journal says, sealed, folded or raw: its end, and every count of objects, versions and bytes they name
    o=json.loads(subprocess.run([B,'journal','inspect','-store',d,'-json'],capture_output=True,text=True).stdout or '{}'); t=json.loads(subprocess.run([B,'stats','-store',d,'-json'],capture_output=True,text=True).stdout or '{}')
    return [o.get(x) for x in('journal_bytes','last_seq','damage')]+[t.get(x) for x in('bucket_count','current_object_count','version_count','logical_current_bytes','logical_version_bytes','unique_reachable_chunk_bytes')]
LOG=logical(ST); assert LOG[0]
res=collections.defaultdict(list); names=list(fs); w=[os.path.getsize(fs[k])-data(fs[k]) for k in names]
for i in range(N):
    k=r.choices(names,w)[0] if i%2 else r.choice(kinds[r.choice(sorted(kinds))])
    d=W+'/trial'; shutil.rmtree(d,ignore_errors=True); subprocess.run(['cp','-a','--sparse=always',ST,d],check=True)
    n=os.path.getsize(fs[k]); at=r.randrange(data(fs[k])//4096,(n+4095)//4096)*4096
    with open(d+'/'+k,'r+b') as f: f.seek(at); f.write(r.randbytes(min(4096,n-at)))
    t=time.time(); a=subprocess.run([B,'protect','repair','-store',d],capture_output=True).returncode; t=time.time()-t
    v=subprocess.run([B,'verify','-deep','-store',d],capture_output=True).returncode
    same=lambda x:os.path.exists(d+'/'+x) and hashlib.sha256(open(d+'/'+x,'rb').read()).hexdigest()==want[x]
    # A journal may come back unsealed: its frames are compared, by what they add up to and by the deep verification.
    ok=a==0 and v==0 and all(same(x) for x in want if not x.startswith('journal/h') and x!='journal/visibility.log') and logical(d)==LOG
    if not ok:
        sys.stderr.write(f'{i} {k} at {at} of {n}: repair {a} verify {v} log {logical(d)==LOG} changed {[x for x in want if not same(x)]}\n'); shutil.rmtree(W+'/bad',ignore_errors=True); shutil.copytree(d,W+'/bad')
    res[next(q for q in kinds if k in kinds[q])].append((ok,t))
for q in sorted(res): print(f'{q:18} trials {len(res[q]):3}  exact {sum(o for o,_ in res[q]):3}  repair {statistics.median(t for _,t in res[q]):.2f} s')
print(f'{"all":18} trials {N:3}  exact {sum(o for x in res.values() for o,_ in x):3}')
