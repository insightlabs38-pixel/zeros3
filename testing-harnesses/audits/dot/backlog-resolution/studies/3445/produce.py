import pathlib,subprocess,sys,os,hashlib,json,struct
from FATtools import Volume,exFAT
base=pathlib.Path(sys.argv[1]);d=base/'zs-exfat3435';p=d/'large3445.img';p.unlink(missing_ok=True);p.touch();os.truncate(p,8<<30)
tool=base/'zs-fat3429/root/usr/sbin'
exFAT.exFATDirentry.GetDosDateTimeEx=staticmethod(lambda:exFAT.exFATDirentry.MakeDosDateTimeEx((2021,1,7,1,13,20)))
subprocess.run([str(tool/'mkfs.exfat'),'-c','4096','-L','ZSLARGE',str(p)],check=True,stdout=sys.stderr)
root=Volume.vopen(str(p),'r+b');assert not isinstance(root,str)
f=root.create('large.bin');f.ftruncate(6<<30);f.seek(0);f.write(bytearray(b'first data'));f.seek((6<<30)-9);f.write(bytearray(b'last data'));f.close();Volume.vclose(root)
with p.open('r+b')as f:
 for off in (0,12*512):
  f.seek(off);b=bytearray(f.read(11*512));b[100:104]=struct.pack('<I',0x12345678);x=0
  for i,q in enumerate(b):
   if i not in (106,107,112):x=(((x>>1)|((x&1)<<31))+q)&0xffffffff
  f.seek(off);f.write(b);f.write(struct.pack('<I',x)*128)
subprocess.run([str(tool/'fsck.exfat'),'-n',str(p)],check=True,stdout=sys.stderr)
print(json.dumps(dict(file=p.name,logical_image=p.stat().st_size,allocated_image=p.stat().st_blocks*512,logical_file=6<<30,head_sha=hashlib.sha256(b'first data').hexdigest(),tail_sha=hashlib.sha256(b'last data').hexdigest(),producer='exfatprogs1.2.9 FATtools1.1.23 ftruncate + selected actual writes; metadata clock pinned and boot serial normalized; no whole image digest'),indent=2))
