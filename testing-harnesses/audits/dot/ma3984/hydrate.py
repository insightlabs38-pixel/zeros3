from pathlib import Path
import concurrent.futures as c, hashlib,json,re,subprocess,tempfile
r=Path(__file__).resolve().parent
m=json.loads((r/'owner-root.json').read_bytes())
assert m['commit']=='aad58753eed8bee18da5e77d9fccb7a55d18a853'
assert m['tree']=='53ad1ad2f3369392267d8d91ab157d40cd61d2b2'
assert len(m['files'])==len({a['path'] for a in m['files']})==379
d=r/'upstream'
d.mkdir(exist_ok=True)
def sha(b): return hashlib.sha1(f'blob {len(b)}\0'.encode()+b).hexdigest()
def one(a):
 n,h,size=(a[k] for k in ('path','sha','size'))
 assert n=='go.mod' or re.fullmatch(r'zeros3[\w.]*\.go',n)
 assert 0<size<=6<<20 and re.fullmatch(r'[0-9a-f]{40}',h)
 paths=[d/n,r.parent/'ma3782'/'upstream'/n]
 if n=='zeros3.go':paths.append(r/'owner.go.tmp')
 for p in paths:
  if p.is_file() and p.stat().st_size==size:
   b=p.read_bytes()
   if sha(b)==h:
    if p!=d/n:
     with tempfile.NamedTemporaryFile(dir=d,delete=False) as f:
      f.write(b); tmp=Path(f.name)
     tmp.replace(d/n)
    return 'existing' if p==d/n else 'reused'
 b=subprocess.check_output(['curl','-fsSL','--retry','2','--max-time','50','--max-filesize',str(size),f'https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/{m["commit"]}/{n}'])
 assert len(b)==size and sha(b)==h,n
 with tempfile.NamedTemporaryFile(dir=d,delete=False) as f:
  f.write(b); tmp=Path(f.name)
 tmp.replace(d/n)
 return 'fetched'
with c.ThreadPoolExecutor(max_workers=4) as workers:
 from collections import Counter
 tally=Counter(workers.map(one,m['files']))
assert sum(tally.values())==379
print(f'DF110/111 379 exact root blobs: {dict(tally)}')
