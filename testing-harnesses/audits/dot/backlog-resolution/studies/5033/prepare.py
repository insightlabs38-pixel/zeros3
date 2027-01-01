import hashlib,json,os,pathlib,tarfile
r=pathlib.Path(__file__).resolve().parents[2];root=r/'fixtures/sync5032';src=[json.loads(l) for l in (r/'studies/5032/out/sources.jsonl').read_text().splitlines()]
for x in src:
 source=root/x['file'];assert hashlib.sha256(source.read_bytes()).hexdigest()==x['sha256']
 p=root/'trees'/x['project']/x['version'];p.mkdir(parents=True,exist_ok=True)
 rows={}
 with tarfile.open(source,'r:gz') as tar:
  for m in tar:
   if not m.isfile():continue
   q=m.name.split('/',1)[1];rel=pathlib.PurePosixPath(q);assert not rel.is_absolute() and '..' not in rel.parts and q not in rows
   h=p.joinpath(*rel.parts);h.parent.mkdir(parents=True,exist_ok=True)
   data=tar.extractfile(m).read();assert len(data)==m.size
   h.write_bytes(data);os.chmod(h,m.mode&0o777)
   # os.utime receives real archived seconds, retaining original fractional time.
   ns=round(m.mtime*1e9);os.utime(h,ns=(ns,ns))
   st=h.stat();rows[q]=dict(size=m.size,sha256=hashlib.sha256(data).hexdigest(),mtime_ns=st.st_mtime_ns,mode=m.mode&0o777)
 target=p.parent/(x['version']+'.json');target.write_text(json.dumps(rows,sort_keys=True,separators=(',',':'))+'\n')
 print(json.dumps(dict(project=x['project'],version=x['version'],source_sha=x['sha256'],manifest=str(target.relative_to(root)),manifest_sha=hashlib.sha256(target.read_bytes()).hexdigest(),files=len(rows)),sort_keys=True),flush=True)
