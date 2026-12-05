#!/usr/bin/env python3
from pathlib import Path
import sys,tarfile,json
out=Path(sys.argv[1]); out.mkdir(parents=True,exist_ok=True)
def uv(n):
 b=bytearray()
 while n>=128: b.append(128|(n&127));n>>=7
 b.append(n);return b
def ops(src,outfile,extra):
 n=0
 with tarfile.open(src,'r:gz') as f, outfile.open('wb') as w:
  for m in f:
   if not m.isfile() or m.size<64 or not m.name.endswith(('.go','.c','.h','.md','.txt','.json')):continue
   p=f.extractfile(m).read(95000)
   for i in range(0,len(p),256):
    k=f"project:{extra}:file:{m.name}:offset:{i:010d}".encode()
    v=p[i:i+256]
    w.write(b'\x01'+uv(len(k))+k+uv(len(v))+v)
    n+=1
    if n>=24000: return n
 return n
n0=ops(sys.argv[2],out/'go.ops','go');n1=ops(sys.argv[3],out/'sqlite.ops','sqlite')
assert min(n0,n1)>=12000,(n0,n1)
families=[]
for lane,ops0,codec in [('go-plain','go.ops','none'),('go-snappy','go.ops',None),('sqlite-zstd','sqlite.ops','zstd')]:
 first={'c':'newdb'}
 if codec:first['codec']=codec
 families.append({'name':lane,'steps':[first,{'c':'apply','batch':256,'ops':ops0},{'c':'flush'},{'c':'snapshot','rev':'final'}],'revs':[{'Rev':'final'}]})
(out/'plan.json').write_text(json.dumps({'Families':families},indent=2))
print(n0,n1)
