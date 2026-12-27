import concurrent.futures, pathlib,json,hashlib,tarfile,urllib.request,os
d=pathlib.Path(__file__).resolve().parent
commits=json.loads((d/'commits.json').read_text())[:3]
def get_pair(c):
 repo=c['repo'];name=repo.replace('/','-')+'-'+c['sha'][:10]
 base=d/'data'/name;base.mkdir(exist_ok=True,parents=True)
 results={}
 for arm,sha in [('parent',c['parent']),('target',c['sha'])]:
  archive=base/(arm+'.tar.gz');url=f'https://codeload.github.com/{repo}/tar.gz/{sha}'
  if not archive.exists():
   with urllib.request.urlopen(url,timeout=45) as r,open(archive,'wb') as f:
    while b:=r.read(1<<20):f.write(b)
  ah=hashlib.file_digest(open(archive,'rb'),'sha256').hexdigest()
  with tarfile.open(archive,'r:gz') as tf:
   infos={}
   for x in tf:
    if not x.isfile():continue
    a=x.name.split('/',1)
    if len(a)!=2 or sha not in a[0]:continue
    rel=a[1]
    if repo=='curl/curl' and rel.startswith('lib/') and rel.endswith(('.c','.h')) or repo=='golang/tools' and rel.endswith('.go') and rel.startswith(('go/','internal/')):
     if 4096<=x.size<=1<<20:
      infos[rel]=(x,tf.extractfile(x).read())
   desired={f['p'] if arm=='parent' else f['n'] for f in c['files'] if f['s']=='renamed' and f['a']+f['d']>0}
   # Fixed deterministic distractors: complete source files, no synthetic edits.
   # Parent and target each include all changed rename candidates above 4 KiB,
   # and hash-selected 160 other actual paths, plus all files changed in the commit.
   changed={f['n'] for f in c['files'] if f['s']=='modified'}
   picked=set(infos)&(desired|changed)
   picked.update(sorted(set(infos)-picked,key=lambda p:hashlib.sha256(p.encode()).digest())[:160])
   records=[]
   for path in sorted(picked):
    b=infos[path][1];blob=hashlib.sha1(f'blob {len(b)}\0'.encode()+b).hexdigest();content=hashlib.sha256(b).hexdigest()
    matched=[f for f in c['files'] if f['s']=='renamed' and f['n']==path]
    if arm=='target' and matched and blob!=matched[0]['sha']:raise ValueError('target blob mismatch '+path)
    dst=base/(arm+'-'+content);dst.write_bytes(b)
    records.append(dict(path=path,blob=blob,sha256=content,bytes=len(b),file=str(dst),rename=path in desired))
  results[arm]=dict(url=url,commit=sha,archive_sha256=ah,archive_bytes=archive.stat().st_size,files=records)
 (base/'manifest.json').write_text(json.dumps(dict(repo=repo,pair=name,renames=c['files'],**results),indent=2))
 return dict(repo=repo,pair=name,counts={k:len(v['files']) for k,v in results.items()},renames={k:sum(x['rename'] for x in v['files']) for k,v in results.items()},archive={k:v['archive_sha256'] for k,v in results.items()})
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as ex:
 reports=list(ex.map(get_pair,commits))
(d/'report.json').write_text(json.dumps(reports,indent=2));print(json.dumps(reports,indent=2))
