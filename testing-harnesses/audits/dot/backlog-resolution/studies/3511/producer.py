import pathlib,sys,os,subprocess,json,hashlib,tempfile,stat,struct
base=pathlib.Path(sys.argv[1]);d=base/'zs-squashfs3511';tool=d/'root/usr/bin';env=dict(os.environ,LD_LIBRARY_PATH=str(d/'root/usr/lib/x86_64-linux-gnu'))
def sha(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  while b:=f.read(1<<20):h.update(b)
 return h.hexdigest()
profiles=[('orig-gzip4k','source','gzip',4096,[]),('orig-gzip128k','source','gzip',131072,[]),('orig-zstd128k','source','zstd',131072,[]),('orig-lz4-64k','source','lz4',65536,[]),('orig-xz128k','source','xz',131072,[]),('orig-plain','source','gzip',4096,['-no-compression']),('hold-gzip128k','hybrid3495-holdout','gzip',131072,[]),('hold-zstd64k','hybrid3495-holdout','zstd',65536,[])]
rows=[]
for name,src,comp,block,flags in profiles:
 root=base/'zs-erofs3448'/src;outputs=[]
 for suffix in ['a','b']:
  p=d/f'{name}-{suffix}.sqfs';p.unlink(missing_ok=True);cmd=[str(tool/'mksquashfs'),str(root),str(p),'-noappend','-processors','1','-all-root','-mkfs-time','1610000000','-all-time','1610000000','-no-progress','-quiet','-comp',comp,'-b',str(block),*flags]
  log=subprocess.run(cmd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True);outputs.append(sha(p))
 assert outputs[0]==outputs[1];p=d/f'{name}-a.sqfs'
 with tempfile.TemporaryDirectory(dir=d)as tmp:
  out=pathlib.Path(tmp)/'out';log=subprocess.run([str(tool/'unsquashfs'),'-processors','1','-no-progress','-d',str(out),str(p)],env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True)
  cnt=0
  for a in root.rglob('*'):
   b=out/a.relative_to(root);assert a.is_symlink()==b.is_symlink();cnt+=1
   if a.is_symlink():assert os.readlink(a)==os.readlink(b)
   elif a.is_file():assert sha(a)==sha(b)
   else:assert b.is_dir()
   if not a.is_symlink():assert stat.S_IMODE(a.stat().st_mode)==stat.S_IMODE(b.stat().st_mode) and {k:os.getxattr(a,k)for k in os.listxattr(a)}=={k:os.getxattr(b,k)for k in os.listxattr(b)}
  assert (out/'large.bin').stat().st_ino==(out/'nested/hard.bin').stat().st_ino
  sparse_allocated=(out/'large-sparse.bin').stat().st_blocks*512 if src!='source' else 0
 with p.open('rb')as f:sb=f.read(96)
 magic,inodes,mtime,bs,frags,codec,blog,fl,ids,major,minor,root_inode,used,idtab,xtab,itab,dtab,ftab,ltab=struct.unpack('<5I6H8Q',sb);assert magic==0x73717368 and major==4 and minor==0 and block==bs
 rows.append(dict(name=name,source=src,codec=comp,block=block,flags=flags,wire_size=p.stat().st_size,wire_sha=outputs[0],bytes_used=used,inodes=inodes,fragments=frags,paths=cnt,root_inode=root_inode,id_table=idtab,xattr_table=xtab,inode_table=itab,dir_table=dtab,fragment_table=ftab,lookup_table=ltab,stored_uid_gid=ids,super_flags=fl,codec_id=codec,extracted_sparse_allocated=sparse_allocated))
print(json.dumps(dict(producer='Debian squashfs-tools 4.6.1',rows=rows),indent=2))
