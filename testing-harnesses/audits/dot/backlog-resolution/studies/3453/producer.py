import pathlib,sys,tarfile,hashlib,subprocess,os,json,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448';src=d/'source';tools=d/'root/usr/bin';out=d/'split3453';out.mkdir(exist_ok=True)
tar=out/'source.tar'
with tarfile.open(tar,'w',format=tarfile.PAX_FORMAT)as t:
 for p in sorted(src.rglob('*')):
  arc=str(p.relative_to(src));info=t.gettarinfo(str(p),arcname=arc);info.uid=info.gid=0;info.uname=info.gname='';info.mtime=1610000000
  if info.isfile():
   for key in sorted(os.listxattr(p)):
    if key.startswith('user.'):
     value=os.getxattr(p,key)
     if all(32<=x<127 for x in value):info.pax_headers['SCHILY.xattr.'+key]=value.decode()
   with p.open('rb')as f:t.addfile(info,f)
  else:t.addfile(info)
print('actual source TAR',tar.stat().st_size,file=sys.stderr)
result=[]
for i in (1,2):
 p=out/f'index-{i}.img';p.unlink(missing_ok=True)
 subprocess.run([str(tools/'mkfs.erofs'),'-b512','--tar=i','-T1610000000','-U12345678-1234-5678-9abc-def012345678','--all-root','--workers=1',str(p),str(tar)],check=True,stdout=sys.stderr,stderr=sys.stderr)
 with tempfile.TemporaryDirectory(dir=out)as x:
  ext=pathlib.Path(x)/'out';ext.mkdir();subprocess.run([str(tools/'fsck.erofs'),'--device='+str(tar),'--extract='+str(ext),'--no-preserve-owner',str(p)],check=True,stdout=sys.stderr,stderr=sys.stderr)
  for q in src.rglob('*'):
   z=ext/q.relative_to(src);assert z.is_symlink()==q.is_symlink()
   if q.is_symlink():assert os.readlink(z)==os.readlink(q)
   elif q.is_file():assert z.read_bytes()==q.read_bytes()
   else:assert z.is_dir()
 result.append(hashlib.sha256(p.read_bytes()).hexdigest())
assert result[0]==result[1]
print(json.dumps(dict(index='index-1.img',index_size=(out/'index-1.img').stat().st_size,index_sha=result[0],tar_size=tar.stat().st_size,tar_sha=hashlib.sha256(tar.read_bytes()).hexdigest(),properties='actual external 512-byte block EROFS metadata index of real tar, two fresh deterministic indexes; fsck explicit device full exact extraction'),indent=2))
