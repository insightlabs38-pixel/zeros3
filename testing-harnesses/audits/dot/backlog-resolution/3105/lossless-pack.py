import gzip,hashlib,json,os,pathlib,shutil
listfile=pathlib.Path('studies/3105/eligible.txt');receipt=pathlib.Path('studies/3105/out/packed.jsonl')
def digest(f):
 h=hashlib.sha256()
 while b:=f.read(1024*1024):h.update(b)
 return h.hexdigest()
for name in listfile.read_text().splitlines():
 p=pathlib.Path(name);q=p.with_name(p.name+'.gz');tmp=q.with_name(q.name+'.tmp')
 if not p.is_file():continue
 assert p.name=='modified.go.txt' and 1800<=int(p.parent.name)<=1900 and (p.parent/'out/qualification.exit').read_text().strip()=='0' and (p.parent/'out/candidate.patch').is_file()
 st=p.stat()
 with p.open('rb') as f:sha=digest(f)
 with tmp.open('wb') as out:
  with gzip.GzipFile(filename='',mode='wb',fileobj=out,compresslevel=3,mtime=0) as gz,p.open('rb') as f:shutil.copyfileobj(f,gz,1024*1024)
  out.flush();os.fsync(out.fileno())
 with gzip.open(tmp,'rb') as f:assert digest(f)==sha
 assert not q.exists();os.rename(tmp,q)
 with receipt.open('a') as f:
  f.write(json.dumps(dict(original=str(p),packed=str(q),bytes=st.st_size,packed_bytes=q.stat().st_size,sha256=sha,mode=st.st_mode&0o777,mtime_ns=st.st_mtime_ns))+'\n');f.flush();os.fsync(f.fileno())
 # Exact compression has been verified and both source paths are in durable
 # receipts. The original is an inactive generated copy, not user input.
 p.unlink()
