#!/usr/bin/env python3
"""Exact 48-bit anchors and compact post-build verification on real byte samples."""
import gzip,hashlib,json,sys
from pathlib import Path

M=(1<<64)-1
MASK=(1<<24)-1
W=16

def mix(z):
 z=((z^(z>>30))*0xbf58476d1ce4e5b9)&M
 z=((z^(z>>27))*0x94d049bb133111eb)&M
 return z^(z>>31)

T=[mix(((i+2)*0x9e3779b97f4a7c15)&M) for i in range(256)]
def rot(h,n):
 return ((h<<n)|(h>>(64-n)))&M
def hashes(data):
 if len(data)<W:return
 h=0
 for c in data[:W]:h=rot(h,1)^T[c]
 for i in range(len(data)-W+1):
  yield mix(h)
  if i+W<len(data):h=rot(h,1)^rot(T[data[i]], W)^T[data[i+W]]

def table_add(buf,get,put,h,off,shift,limit=(1<<24)-1,drop=4):
 slot=h>>shift
 tag=(h>>8)&limit
 same=0
 for _ in range(16):
  pos,t=get(buf,slot)
  if pos==0:
   put(buf,slot,off+1,tag)
   return True
  if t==tag:
   same+=1
   if same>=drop:return False
  slot=(slot+1)&((1<<(64-shift))-1)
 return False

def get64(a,i):return a[i]&((1<<40)-1),a[i]>>40
def put64(a,i,p,t):a[i]=(t<<40)|p
def get48(a,i):
 j=6*i
 return int.from_bytes(a[j:j+3],"little"),int.from_bytes(a[j+3:j+6],"little")
def put48(a,i,p,t):
 j=6*i
 a[j:j+6]=p.to_bytes(3,"little")+t.to_bytes(3,"little")
def get32(a,i):return a[i]&MASK,a[i]>>24
def put32(a,i,p,t):a[i]=(t<<24)|p

def candidates(a,get,h,shift,limit):
 slot=h>>shift
 for _ in range(16):
  p,t=get(a,slot)
  if p==0:break
  if t==(h>>8)&limit:yield p-1
  slot=(slot+1)&((1<<(64-shift))-1)

def measure(base,target):
 n=16
 while n<2*(len(base)+65): n*=2
 shift=65-n.bit_length()
 a=[0]*n
 b=bytearray(n*6)
 for i,h in enumerate(hashes(base)):
  assert table_add(a,get64,put64,h,i,shift)==table_add(b,get48,put48,h,i,shift)
 assert all(get64(a,i)==get48(b,i) for i in range(n))
 narrow=[0]*n
 for i in range(n):
  p,t=get64(a,i)
  put32(narrow,i,p,t&255)
 extra=0
 cumulative=0
 count=0
 for j,h in enumerate(hashes(target)):
  p=list(candidates(a,get64,h,shift,MASK))
  q=list(candidates(b,get48,h,shift,MASK))
  r=list(candidates(narrow,get32,h,shift,255))
  assert p==q
  good=lambda offs:[i for i in offs if base[i:i+W]==target[j:j+W]]
  assert good(p)==good(r)
  extra+=len(r)-len(p);cumulative+=len(p)
  count+=1
 return dict(slots=n, exact_lookup=count, bytes64=8*n,bytes48=6*n,bytes32=4*n,full_tag_candidate_checks=cumulative,low_tag_extra_checks=extra)

def main():
 names=[Path(x) for x in sys.argv[1:]]
 bound=bytearray(6);put48(bound,0,MASK,MASK);assert get48(bound,0)==(MASK,MASK)
 originals=[0]*16;narrow=[0]*16
 for i,t in enumerate([1,257,513,769,1025,1281]):
  assert table_add(originals,get64,put64,t<<8,i,60,limit=MASK)
  kept=table_add(narrow,get32,put32,t<<8,i,60,limit=255)
  assert kept==(i<4)
 out={"insertion_foil":{"full":6,"truncated":4},"corpora":{}}
 for a,b in zip(names[::2],names[1::2]):
  x={}
  for lane in ("compressed","members"):
   if lane=="compressed":p,q=[o.read_bytes()[:196608] for o in (a,b)]
   else:
    with gzip.open(a) as aa, gzip.open(b) as bb:p,q=[o.read(196608) for o in (aa,bb)]
   x[lane]=measure(p,q)
  out["corpora"][a.name]={"layers":x,"sha256":{p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in (a,b)}}
 print(json.dumps(out,indent=2,sort_keys=True))

if __name__=="__main__":main()
