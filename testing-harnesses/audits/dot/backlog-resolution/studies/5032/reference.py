import collections,hashlib,json,pathlib,tarfile
r=pathlib.Path(__file__).resolve().parents[2];out=r/'fixtures/sync5032'; sources=[json.loads(l) for l in (r/'studies/5032/out/sources.jsonl').read_text().splitlines()]
assert len(sources)==4
for project in ('pip','setuptools'):
 old={}
 for i,x in enumerate(y for y in sources if y['project']==project):
  p=out/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['sha256']
  rows={}; times=collections.Counter()
  with tarfile.open(p,'r:gz') as tar:
   for m in tar:
    if not m.isfile():continue
    q=m.name.split('/',1)[1]; path=pathlib.PurePosixPath(q)
    assert not path.is_absolute() and '..' not in path.parts and q not in rows
    b=tar.extractfile(m).read();assert len(b)==m.size
    rows[q]=(m.size,m.mtime,hashlib.sha256(b).hexdigest())
    times[m.mtime]+=1
  candidates=[(q,v) for q,v in rows.items() if q in old and v[:2]==old[q][:2]]
  mismatches=[(q,v) for q,v in candidates if v[2]!=old[q][2]]
  print(json.dumps(dict(project=project,version=x['version'],files=len(rows),total=sum(x[0] for x in rows.values()),times=times.most_common(5),same_size_time=len(candidates),same_size_time_bytes=sum(v[0] for q,v in candidates),stale=[dict(path=q,size=v[0],mtime=v[1],old_sha=old[q][2],sha=v[2]) for q,v in mismatches],epoch_reread=sum(v[0] for q,v in candidates if v[1]==0),epoch_fixes=sum(v[1]==0 for q,v in mismatches)),sort_keys=True))
  old=rows
