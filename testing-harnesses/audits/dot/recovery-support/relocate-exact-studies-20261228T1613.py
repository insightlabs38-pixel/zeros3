import pathlib,shutil,hashlib,os,json,time
src=pathlib.Path('/tmp/zs-resume/studies');dest=pathlib.Path('/workspace/scratch/59970b1bf780/zs-verified-relocated');dest.mkdir(exist_ok=True)
names=['2223','2166','1937','2343','2198','1693','1682','1791','1778','1989']
def inventory(p):
 result={}
 for f in sorted(p.rglob('*')):
  rel=str(f.relative_to(p))
  if f.is_symlink():result[rel]=('link',os.readlink(f))
  elif f.is_file():
   h=hashlib.sha256()
   with f.open('rb') as raw:
    for b in iter(lambda:raw.read(1<<20),b''):h.update(b)
   result[rel]=('file',f.stat().st_size,h.hexdigest())
  elif f.is_dir():result[rel]=('dir',)
 return result
rows=[]
for n in names:
 p=src/n;q=dest/('study-'+n)
 if not p.is_dir() or p.is_symlink() or q.exists():continue
 # Old completed research directories only, never an active queued study.
 if time.time()-p.stat().st_mtime<86400:continue
 a=inventory(p);tmp=q.with_name(q.name+'.partial');shutil.copytree(p,tmp,symlinks=True)
 assert a==inventory(tmp) and a==inventory(p)
 os.replace(tmp,q)
 old=p.with_name(p.name+'.relocated-old')
 p.rename(old);p.symlink_to(q,target_is_directory=True)
 assert a==inventory(p)
 shutil.rmtree(old)
 rows.append(dict(study=n,paths=len(a),bytes=sum(x[1] for x in a.values() if x[0]=='file'),inventory_sha256=hashlib.sha256(json.dumps(a,sort_keys=True).encode()).hexdigest()))
 pathlib.Path('/workspace/scratch/59970b1bf780/zs-relocation-20261228T1613.json').write_text(json.dumps(rows,indent=2)+'\n')
print('relocated',len(rows),'bytes',sum(r['bytes'] for r in rows),'all inventories exact')
