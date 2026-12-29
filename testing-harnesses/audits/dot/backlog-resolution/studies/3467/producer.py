import pathlib,sys,os,subprocess,hashlib,json,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448'/'sparse3467';d.mkdir(exist_ok=True);src=d/'source';src.mkdir(exist_ok=True);p=src/'sparse.bin';go=(base/'zs-dot.xdz0Ui/toolchain/go/bin/go').read_bytes()
with p.open('wb')as f:
 f.truncate(64<<20)
 for i,off in enumerate((0,16<<20,63<<20)):
  f.seek(off);f.write(go[i*8192:(i+1)*8192])
(src/'plain.txt').write_bytes(b'actual sparse native tar interoperability\n')
for x in [src,*src.iterdir()]:os.utime(x,(1610000000,1610000000))
tar=d/'sparse.tar';subprocess.run(['tar','--format=pax','--sparse','--sort=name','--mtime=@1610000000','--owner=0','--group=0','--numeric-owner','--pax-option=delete=atime,delete=ctime','-C',str(src),'-cf',str(tar),'.'],check=True)
tool=base/'zs-erofs3448/root/usr/bin';img=d/'index.img';img.unlink(missing_ok=True);q=subprocess.run([str(tool/'mkfs.erofs'),'-b512','--tar=i','-T1610000000','-U12345678-1234-5678-9abc-def012345678','--all-root','--workers=1',str(img),str(tar)],capture_output=True)
out=dict(tar_size=tar.stat().st_size,tar_sha=hashlib.sha256(tar.read_bytes()).hexdigest(),logical_file=p.stat().st_size,host_allocated=p.stat().st_blocks*512,source_sha=hashlib.sha256(p.read_bytes()).hexdigest(),producer_exit=q.returncode,producer_stderr=q.stderr.decode(errors='replace')[-2000:])
if q.returncode==0:
 with tempfile.TemporaryDirectory(dir=d)as tmp:
  ext=pathlib.Path(tmp)/'out';ext.mkdir();r=subprocess.run([str(tool/'fsck.erofs'),'--device='+str(tar),'--extract='+str(ext),'--no-preserve-owner',str(img)],capture_output=True)
  out.update(fsck_exit=r.returncode,fsck_stderr=r.stderr.decode(errors='replace')[-2000:])
  if (ext/'sparse.bin').is_file():out['restored_sha']=hashlib.sha256((ext/'sparse.bin').read_bytes()).hexdigest();out['restored_size']=(ext/'sparse.bin').stat().st_size
print(json.dumps(out,indent=2))
