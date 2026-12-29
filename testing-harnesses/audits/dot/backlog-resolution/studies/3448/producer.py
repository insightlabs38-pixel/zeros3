import pathlib,sys,os,subprocess,hashlib,json,tempfile,stat
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448';t=d/'root/usr/bin';src=d/'source';src.mkdir(exist_ok=True)
go=(base/'zs-dot.xdz0Ui/toolchain/go/bin/go').read_bytes();raw=(base/'zs-vhd3360/ext2.raw').read_bytes()
for q in ('nested','many'): (src/q).mkdir(exist_ok=True)
files={'empty':b'','tiny.txt':b'actual EROFS inline semantic fixture\n','page.bin':raw[:4096],'tail.bin':go[:4103],'large.bin':go[:1048576+19],'nested/é漢字.bin':raw[4096:12345],'repeat.bin':(go[:4096]+raw[:4096])*128,'same.bin':(go[:4096]+raw[:4096])*128}
for i in range(1200):files[f'many/entry-{i:04d}.txt']=go[i*11:i*11+23]
for n,b in files.items():p=src/n;p.write_bytes(b);p.chmod(0o640)
hard=src/'nested/hard.bin';hard.unlink(missing_ok=True);os.link(src/'large.bin',hard)
link=src/'nested/link';link.unlink(missing_ok=True);link.symlink_to('../tiny.txt')
for n in ('tiny.txt','tail.bin','nested/é漢字.bin'):
 os.setxattr(src/n,'user.example',b'actual metadata value')
os.setxattr(src/'large.bin','user.unique',b'long inode attribute'+bytes(range(255)))
for p in [src,*src.rglob('*')]:
 os.utime(p,(1610000000,1610000000),follow_symlinks=False)
def namespace(root):
 rows=[]
 for p in sorted(root.rglob('*')):
  s=p.lstat();r=dict(path=str(p.relative_to(root)),kind='dir'if stat.S_ISDIR(s.st_mode)else 'link'if stat.S_ISLNK(s.st_mode)else 'file',mode=stat.S_IMODE(s.st_mode))
  if r['kind']=='link':r['target']=os.readlink(p)
  elif r['kind']=='file':r['size']=s.st_size;r['sha']=hashlib.sha256(p.read_bytes()).hexdigest()
  if r['kind']!='link':r['xattrs']={a:hashlib.sha256(os.getxattr(p,a)).hexdigest()for a in sorted(os.listxattr(p))if a.startswith('user.')}
  rows.append(r)
 return rows
expected=namespace(src);out=[]
for name,flags in [('compact',['-E','force-inode-compact']),('extended',['-E','force-inode-extended']),('chunked',['--chunksize=4096','-E','force-inode-blockmap']),('lz4',['-zlz4hc,level=9'])]:
 results=[]
 for k in (1,2):
  p=d/f'{name}-{k}.img';p.unlink(missing_ok=True)
  subprocess.run([str(t/'mkfs.erofs'),'-T1610000000','-U12345678-1234-5678-9abc-def012345678','--all-root','-L','ZSEROFS','--workers=1',*flags,str(p),str(src)],check=True,stdout=sys.stderr,stderr=sys.stderr)
  with tempfile.TemporaryDirectory(dir=d)as tmp:
   extract=pathlib.Path(tmp)/'out';extract.mkdir();subprocess.run([str(t/'fsck.erofs'),'--extract='+str(extract),'--xattrs','--no-preserve-owner',str(p)],check=True,stdout=sys.stderr,stderr=sys.stderr)
   got=namespace(extract);assert got==expected,(name,next(((a,b)for a,b in zip(expected,got)if a!=b),None),len(got),len(expected))
  wire=hashlib.sha256(p.read_bytes()).hexdigest();results.append(wire)
 assert results[0]==results[1],(name,results)
 out.append(dict(file=f'{name}-1.img',size=(d/f'{name}-1.img').stat().st_size,wire_sha=results[0],profile=name,records=len(expected)))
print(json.dumps(dict(producers=out,namespace=expected,go_sha=hashlib.sha256(go).hexdigest(),raw_sha=hashlib.sha256(raw).hexdigest(),producer='Debian erofs-utils1.8.6 official signed package; independent twice-built byte-identical images and fsck extraction'),indent=2,ensure_ascii=False))
