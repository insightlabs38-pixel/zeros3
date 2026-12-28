import pathlib,hashlib,os,json
root=pathlib.Path('/workspace/scratch/59970b1bf780');names=['zs-ipc3210','zs-ipc3211','zs-alp-holdout3188','zs-alp-crc3193','zs-geo-semantic3201']
def sha(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  while b:=f.read(1<<20):h.update(b)
 return h.hexdigest()
rows=[]
for name in names:
 a=root/name;b=root/(name+'-replay')
 if not a.is_dir() or not b.is_dir():continue
 for p in sorted(b.iterdir()):
  q=a/p.name
  if not p.is_file() or p.is_symlink() or not q.is_file() or q.is_symlink():continue
  st=p.stat();qt=q.stat()
  if st.st_ino==qt.st_ino or st.st_size!=qt.st_size or (st.st_mode&0o777)!=(qt.st_mode&0o777):continue
  h=sha(p)
  if sha(q)!=h:continue
  tmp=p.with_name(p.name+'.linktmp')
  assert not tmp.exists();os.link(q,tmp);assert sha(tmp)==h;os.replace(tmp,p);assert sha(p)==h and p.stat().st_ino==q.stat().st_ino
  rows.append(dict(original=str(q),replay=str(p),bytes=st.st_size,sha256=h))
print(json.dumps(dict(rows=rows,count=len(rows),saved=sum(x['bytes'] for x in rows)),indent=2))
