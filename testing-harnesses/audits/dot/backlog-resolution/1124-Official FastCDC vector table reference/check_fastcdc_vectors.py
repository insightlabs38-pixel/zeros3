"""Independent small reference of the published Rust v2020 cut geometry (49c3d0b)."""
import hashlib,pathlib,re
root=pathlib.Path(__file__).resolve().parent
src=(root/"vectors/SekienAkashita.jpg").read_bytes()
assert hashlib.sha256(src).hexdigest()=="d9e749d9367fc908876749d6502eb212fee88c9a94892fb07da5ef3ba8bc39ed"
panels={}
for l in (root/"fastcdc2020_test_vectors.txt").read_text().splitlines():
 if l.startswith("# Seed:"):seed=int(l.split(":")[1]);panels[seed]=[]
 elif l and not l.startswith("#"):
  o,n,h,fp=l.split();panels[seed].append((int(o),int(n),h,int(fp)))
mask64=(1<<64)-1
# Average 16KiB (log2=14), normalization 2, masks from pinned reference table.
small=0x0000d90303537000
large=0x0000d90103530000
def cut(d,g):
 n=len(d)
 if n<=4096:return n,0
 n=min(n,65535);center=min(n,16384);h=0;i=4096//2
 for end,mask in ((center//2,small),(n//2,large)):
  while i<end:
   a=i*2
   h=((h<<2)+(g[d[a]]<<1))&mask64
   if not h&(mask<<1):return a,h
   h=(h+g[d[a+1]])&mask64
   if not h&mask:return a+1,h
   i+=1
 return n,h
for label,repeats in (("literal-MD5-byte",1),("repeated-64-MD5",64)):
 for seed,want in panels.items():
  g=[int.from_bytes(hashlib.md5(bytes([i])*repeats).digest()[:8],"big")^seed for i in range(256)]
  off=0;actual=[]
  while off<len(src):
   length,fp=cut(src[off:],g)
   assert length>0
   actual.append((off,length,hashlib.sha256(src[off:off+length]).hexdigest(),fp))
   off+=length
  print(label,"seed",seed,"actual_chunks",len(actual),"expected",len(want),"all_with_fingerprint",actual==want)
