import pathlib,sys,hashlib,json,subprocess,tempfile,os
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448';t=d/'root/usr/bin';source=d/'source';results=[]
for i in (1,2):
 p=d/f'legacy-{i}.img';p.unlink(missing_ok=True)
 subprocess.run([str(t/'mkfs.erofs'),'-T1610000000','-U12345678-1234-5678-9abc-def012345678','--all-root','--workers=1','-E','legacy-compress','-zlz4hc,level=9',str(p),str(source)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
 with tempfile.TemporaryDirectory(dir=d)as tmp:
  o=pathlib.Path(tmp)/'out';o.mkdir();subprocess.run([str(t/'fsck.erofs'),'--extract='+str(o),'--xattrs','--no-preserve-owner',str(p)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  for a in source.rglob('*'):
   b=o/a.relative_to(source);assert b.is_symlink()==a.is_symlink()
   if a.is_symlink():assert os.readlink(a)==os.readlink(b)
   elif a.is_file():assert a.read_bytes()==b.read_bytes()
   else:assert b.is_dir()
 results.append(hashlib.sha256(p.read_bytes()).hexdigest())
assert results[0]==results[1]
print(json.dumps(dict(file='legacy-1.img',size=(d/'legacy-1.img').stat().st_size,wire_sha=results[0],producer='official erofs-utils1.8.6 legacy-compress LZ4HC, two actual fresh images and exact fsck extraction'),indent=2))
