"""Independent healthy official fixture reference, literal simple RepMax algorithm."""
import hashlib, pathlib, re
root=pathlib.Path(__file__).resolve().parent
src=(root/"vectors/SekienAkashita.jpg").read_bytes()
assert hashlib.sha256(src).hexdigest()=="d9e749d9367fc908876749d6502eb212fee88c9a94892fb07da5ef3ba8bc39ed"
panels={}
for l in (root/"repmaxcdc_test_vectors.txt").read_text().splitlines():
 if l.startswith("# MinSize="):
  ms,hs=map(int,re.findall(r'\d+',l));panels[ms,hs]=[]
 elif l and not l.startswith("#"):
  o,n,h=l.split();panels[ms,hs].append((int(o),int(n),h))
gear_text=(root/"upstream1123_gear_table.go").read_text()
up=[int(v,16) for v in re.findall(r'0x[0-9a-f]+',gear_text)]
assert len(up)==256
md=[int.from_bytes(hashlib.md5(bytes([i])).digest()[:8],"big") for i in range(256)]
mask=(1<<64)-1
def chunks(gear,n,horizon):
 off=0;out=[]
 while off<len(src):
  d=src[off:off+2*n+horizon]
  if len(d)<2*n:
   cut=len(d)
  else:
   d=d[:-n];initial=0
   for x in d[n-64:n]:initial=((initial<<1)+gear[x])&mask
   while True:
    roll=best=initial;best_off=0
    for i,x in enumerate(d[n:],1):
     roll=((roll<<1)+gear[x])&mask
     if roll>best:best=roll;best_off=i
    if best_off<n:
     cut=n+best_off;break
    d=d[:best_off]
  assert cut>0
  out.append((off,cut,hashlib.sha256(src[off:off+cut]).hexdigest()));off+=cut
 assert off==len(src)
 return out
for name,gear in [("REAPI-described-MD5-byte",md),("upstream-FastCDC-table",up)]:
 for (n,h),expect in panels.items():
  actual=chunks(gear,n,h)
  print(name,n,h,len(actual),len(expect),actual==expect)
