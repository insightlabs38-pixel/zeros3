import collections,hashlib,json,pathlib,tarfile
root=pathlib.Path(__file__).resolve().parents[2]; fixtures=root/'fixtures/tar5030'
sources=[json.loads(x) for x in (root/'studies/5030/out/sources.jsonl').read_text().splitlines()]
assert len(sources)==9
thresholds=[(4096,1<<20),(16384,1<<20),(65536,1<<20),(16384,4<<20),(65536,4<<20)]
for project in sorted({x['project'] for x in sources}):
 history={t:{} for t in thresholds}
 for gen,x in enumerate(y for y in sources if y['project']==project):
  p=fixtures/x['file']; assert hashlib.sha256(p.read_bytes()).hexdigest()==x['sha256']
  rows=[]; names=set(); counts=collections.Counter()
  with tarfile.open(p,'r:gz') as tar:
   for m in tar:
    name=m.name.split('/',1)[-1]; counts['entries']+=1
    if not m.isfile() or m.issparse(): continue
    assert name not in names,(project,name); names.add(name)
    f=tar.extractfile(m); h=hashlib.sha256(); n=0
    while b:=f.read(1<<16): h.update(b); n+=len(b)
    assert n==m.size
    rows.append((name,n,h.hexdigest()));counts['bytes']+=n;counts['regular']+=1
  for lo,hi in thresholds:
   old=history[lo,hi]; eligible=[(p,n,h) for p,n,h in rows if lo<=n<=hi]; hits=[(p,n,h) for p,n,h in eligible if (n,h) in old]; aliases=[(p,n,h) for p,n,h in hits if p not in old[n,h]]
   # Cost includes a conservative JSON member descriptor estimate, not storage savings.
   desc=sum(len(json.dumps({'key':'tar-sha256:'+h,'path':p},separators=(',',':')).encode())+1 for p,n,h in eligible)
   d=dict(project=project,generation=gen,version=x['version'],source_sha=x['sha256'],min=lo,max=hi,entries=counts['entries'],regular=counts['regular'],decoded=counts['bytes'],eligible=len(eligible),eligible_bytes=sum(t[1] for t in eligible),hits=len(hits),hit_bytes=sum(t[1] for t in hits),aliases=len(aliases),alias_bytes=sum(t[1] for t in aliases),member_receipt_json_bytes=desc)
   print(json.dumps(d,sort_keys=True),flush=True)
   for p,n,h in eligible: old.setdefault((n,h),set()).add(p)
