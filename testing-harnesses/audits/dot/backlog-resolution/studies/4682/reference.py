"""ReFS upstream self-record CRC study: exact v3 control, v1 unknown."""
import pathlib,struct,json,hashlib
root=pathlib.Path('studies/4680/fixtures');sha=lambda b:hashlib.sha256(b).hexdigest()
def crc(z,width,poly,seed,ref,xor):
 m=(1<<width)-1;c=seed;table=[]
 for i in range(256):
  q=i if ref else i<<(width-8)
  for _ in range(8):q=(q>>1)^(poly if q&1 else 0) if ref else ((q<<1)&m)^(poly if q>>(width-1) else 0)
  table.append(q)
 for b in z:
  c=table[(c^b)&255]^(c>>8) if ref else table[((c>>(width-8))^b)&255]^((c<<8)&m)
 return c^xor
rows=[]
for kind in ('superblock','checkpoint'):
 for j in (1,2):
  b=(root/f'fsrefs_test_{kind}_data{j}.bin').read_bytes();h=48 if j==1 else 80;u=lambda p:struct.unpack_from('<I',b,p)[0];off,size=(u(h+40),u(h+44)) if kind=='superblock' else (u(h+8),u(h+12));base=8 if j==1 else 32;co=b[off+base+3];n=struct.unpack_from('<H',b,off+base+4)[0];a=off+base+co;expected=int.from_bytes(b[a:a+n],'little');width=n*8;m=(1<<width)-1;polys=[(0x1edc6f41,False),(0x82f63b78,True)] if n==4 else [(0x42f0e1eba9ea3693,False),(0xc96c5795d7870f42,True),(0xd800000000000000,True),(0x95ac9329ac4bc9b5,True)]
  matches=[];zero=b[:off]+bytes(size)+b[off+size:];variants={'zero-self':zero,'zero-check':b[:a]+bytes(n)+b[a+n:],'skip-check':b[:a]+b[a+n:],'prefix':b[:off],'suffix':b[off+size:]}
  if j==1:
   variants.update({f'zero-self-prefix-{k}':zero[:k] for k in (4096,8192,16384)})
   variants['zero-self-after-header']=zero[h:]
  for name,z in variants.items():
   for poly,ref in polys:
    for seed in (0,m):
     for xor in (0,m):
      v=crc(z,width,poly,seed,ref,xor)
      if v==expected:matches.append(dict(coverage=name,poly=hex(poly),reflected=ref,seed=hex(seed),xor=hex(xor),value=hex(v)))
  rows.append(dict(kind=kind,version=1 if j==1 else 3,sourceSHA=sha(b),selfOffset=off,selfBytes=size,expected=hex(expected),matches=matches))
assert all(any(x['coverage']=='zero-self' and x['poly']=='0x82f63b78' and x['seed']=='0xffffffff' and x['xor']=='0xffffffff' for x in r['matches']) for r in rows if r['version']==3)
print(json.dumps(dict(rows=rows),separators=(',',':')))
