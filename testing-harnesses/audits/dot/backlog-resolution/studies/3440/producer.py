import pathlib,subprocess,sys,os,hashlib,json
from FATtools import Volume,exFAT
import struct
exFAT.exFATDirentry.GetDosDateTimeEx=staticmethod(lambda:exFAT.exFATDirentry.MakeDosDateTimeEx((2021,1,7,1,13,20)))
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
p=out/'actual.img';p.unlink(missing_ok=True);p.touch();os.truncate(p,16<<20)
tool=base/'zs-fat3429/root/usr/sbin'
subprocess.run([str(tool/'mkfs.exfat'),'-c','4096','-L','ZSEXTERNAL',str(p)],check=True,stdout=sys.stderr)
root=Volume.vopen(str(p),'r+b');assert not isinstance(root,str)
src=(base/'zs-dot.xdz0Ui/toolchain/go/bin/go').read_bytes()
raw=(base/'zs-vhd3360/ext2.raw').read_bytes()
expected={}
def put(d,name,data,key=None):
 h=d.create(name);h.write(bytearray(data));h.close();expected[key or name]=hashlib.sha256(data).hexdigest()
put(root,'Long café 漢字 ★.bin',src[:20000])
put(root,'empty.txt',b'')
d=root.mkdir('Nested Dir');assert d
put(d,'nested.bin',raw[:65536],'Nested Dir/nested.bin')
# Produce fragmented allocation with the external writer, not handcrafted FAT entries.
for i in range(10):put(root,f'fill{i:02d}.bin',bytes([i+1])*(1<<20))
for i in range(0,10,2):
 root.erase(f'fill{i:02d}.bin');expected.pop(f'fill{i:02d}.bin')
put(root,'fragmented.bin',bytes(range(256))*(8<<20>>8))
Volume.vclose(root)
# exfatprogs supplies a random/clock-derived volume serial. Normalize only
# this identifier in each boot copy and regenerate its specified checksum.
with p.open('r+b') as f:
 for off in (0,12*512):
  f.seek(off);b=bytearray(f.read(11*512));b[100:104]=struct.pack('<I',0x12345678);x=0
  for i,q in enumerate(b):
   if i in (106,107,112):continue
   x=(((x>>1)|((x&1)<<31))+q)&0xffffffff
  f.seek(off);f.write(b);f.write(struct.pack('<I',x)*128)

subprocess.run([str(tool/'fsck.exfat'),'-n',str(p)],check=True,stdout=sys.stderr)
print(json.dumps(dict(file=p.name,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),expected=expected,producer='exfatprogs 1.2.9 mkfs + FATtools 1.1.23 actual writes'),indent=2,ensure_ascii=False))
