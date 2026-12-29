import pathlib,sys,os,subprocess,json,hashlib,shutil,tempfile,stat
base=pathlib.Path(sys.argv[1]);d=base/'zs-squashfs3511';tool=d/'root/usr/bin';env=dict(os.environ,LD_LIBRARY_PATH=str(d/'root/usr/lib/x86_64-linux-gnu'))
source=d/'bin3518';source.mkdir(exist_ok=True);bins=[]
for name in ['bash','curl','grep','sed']:
 p=pathlib.Path(shutil.which(name)).resolve();dst=source/name;shutil.copyfile(p,dst);dst.chmod(0o755);os.utime(dst,(1610000000,1610000000));bins.append(dict(name=name,sha=hashlib.sha256(dst.read_bytes()).hexdigest(),size=dst.stat().st_size))
rows=[]
for name,src,flags in [('xz-bcj',source,['-Xbcj','x86']),('xz-no-bcj',source,[]),('xz-small-dict',source,['-Xdict-size','8K']),('xz-sparse64k',base/'zs-erofs3448/hybrid3495-holdout',[])]:
 values=[]
 for suf in ['a','b']:
  p=d/f'{name}-{suf}.sqfs';p.unlink(missing_ok=True);subprocess.run([str(tool/'mksquashfs'),str(src),str(p),'-noappend','-processors','1','-all-root','-mkfs-time','1610000000','-all-time','1610000000','-no-progress','-quiet','-comp','xz','-b','65536',*flags],env=env,check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  values.append(hashlib.sha256(p.read_bytes()).hexdigest())
 assert values[0]==values[1];p=d/f'{name}-a.sqfs'
 with tempfile.TemporaryDirectory(dir=d)as tmp:
  out=pathlib.Path(tmp)/'out';subprocess.run([str(tool/'unsquashfs'),'-processors','1','-no-progress','-d',str(out),str(p)],env=env,check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  for a in src.rglob('*'):
   b=out/a.relative_to(src)
   if a.is_symlink():assert os.readlink(a)==os.readlink(b)
   elif a.is_file():assert a.read_bytes()==b.read_bytes()
 rows.append(dict(name=name,wire_size=p.stat().st_size,wire_sha=values[0],flags=flags))
print(json.dumps(dict(binaries=bins,rows=rows),indent=2))
