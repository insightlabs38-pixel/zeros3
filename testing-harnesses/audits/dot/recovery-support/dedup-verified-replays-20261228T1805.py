import pathlib,hashlib,json,os,stat
root=pathlib.Path('/workspace/scratch/59970b1bf780');pairs=[('zs-cog3062','zs-cog3063-replay'),('zs-tiff-layout3076','zs-tiff-layout3076-replay'),('zs-cog-multipart3084','zs-cog-multipart3084-replay'),('zs-tiledb-largegeneric3079','zs-tiledb-largegeneric3079-replay')];out=[]
def sha(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
for a,b in pairs:
 src,dst=root/a,root/b
 if not src.is_dir() or not dst.is_dir():continue
 index={}
 for p in src.rglob('*'):
  if p.is_file() and not p.is_symlink() and p.stat().st_size>1024*1024:index.setdefault(p.stat().st_size,[]).append(p)
 for p in dst.rglob('*'):
  if not p.is_file() or p.is_symlink() or p.stat().st_size<=1024*1024:continue
  st=p.stat();q=src/p.relative_to(dst);candidates=([q] if q.is_file() and not q.is_symlink() and q.stat().st_size==st.st_size else [])+index.get(st.st_size,[])
  digest=sha(p);chosen=None
  for q in candidates:
   a=q.stat()
   if a.st_dev==st.st_dev and stat.S_IMODE(a.st_mode)==stat.S_IMODE(st.st_mode) and sha(q)==digest:chosen=q;break
  if chosen is None or os.path.samefile(p,chosen):continue
  if p.stat().st_mtime_ns!=st.st_mtime_ns or p.stat().st_size!=st.st_size:continue
  tmp=p.with_name(p.name+'.verified-link');assert not tmp.exists();os.link(chosen,tmp);assert sha(tmp)==digest;os.replace(tmp,p);assert os.path.samefile(p,chosen) and sha(p)==digest
  out.append(dict(original=str(chosen.relative_to(root)),replay=str(p.relative_to(root)),sha256=digest,bytes=st.st_size,prior_replay_mtime_ns=st.st_mtime_ns,mode=oct(stat.S_IMODE(st.st_mode)),original_inode=chosen.stat().st_ino,prior_replay_inode=st.st_ino))
  pathlib.Path('recovery-support/dedup-verified-replays-20261228T1805.json').write_text(json.dumps(dict(operation='same filesystem hardlink of exact immutable generated replay duplicates; both filenames retained, no original content change',records=out),indent=2)+'\n')
print('exact replay hardlinks',len(out),'avoided duplicate bytes',sum(x['bytes'] for x in out))
