"""Actual native segment membership/order/trace, deterministic substitute payload bytes for host allocation.
Never edits native cache files; old whole-CRC framing is explicitly not hole-punch-compatible."""
import json,hashlib,os,subprocess,struct,sys,tempfile,random
from pathlib import Path
base=Path(sys.argv[1]);out=Path(sys.argv[2]);snap=json.loads((base/'physical-snapshots.json').read_text());trace=json.loads((base/'trace.json').read_text())
P=4096
def blocks(p):return p.stat().st_blocks*512
def write_sync(p,b):
 with p.open('wb')as f:f.write(b);f.flush();os.fsync(f.fileno())
def keybytes(k):return k[0].encode()+bytes.fromhex(k[1:])
def payload(k,z):return hashlib.shake_256(keybytes(k)+struct.pack('<I',z)).digest(z)
def build(files):
 seg=[];live={}
 for f in sorted(files,key=lambda x:x['Name']):
  if not f['Name'].startswith('B'):continue
  # Native exact header/record size; substitute payload only; trailer is shadow checksum marker.
  b=bytearray(b'ZPB1');ordinal=len(seg)
  for m in f['Members']:
   k=m['Name'];z=m['Z'];start=len(b);b+=keybytes(k)+struct.pack('<I',0xffffffff if m['Tomb']else z)
   if m['Tomb']:live.pop(k,None);continue
   b+=payload(k,z);live[k]=(ordinal,start,37+z,hashlib.sha256(b[start:]).digest())
  b+=b'xxxx';assert len(b)==f['Logical'],(f['Name'],len(b),f['Logical'])
  seg.append((f['Name'],bytes(b)))
 return seg,live
def descriptor(seg,keep):
 b=bytearray(b'Z5HM1'+struct.pack('<II',len(seg),len(keep)))
 for name,body in seg:b+=struct.pack('<H',len(name))+name.encode()+hashlib.sha256(body).digest()+struct.pack('<Q',len(body))
 for k,(sid,off,n,dig) in sorted(keep.items()):
  b+=keybytes(k)+struct.pack('<IQI',sid,off,n)+dig
 b+=hashlib.sha256(b).digest();return bytes(b)
def checkdesc(seg,keep,b):
 assert hashlib.sha256(b[:-32]).digest()==b[-32:]
 assert b[:5]==b'Z5HM1';nseg,nrec=struct.unpack_from('<II',b,5);assert nseg==len(seg)and nrec==len(keep)
 i=13
 for name,body in seg:
  n=struct.unpack_from('<H',b,i)[0];i+=2;assert b[i:i+n].decode()==name;i+=n
  assert b[i:i+32]==hashlib.sha256(body).digest();i+=32
  assert struct.unpack_from('<Q',b,i)[0]==len(body);i+=8
 seen={}
 for _ in range(nrec):
  k=chr(b[i])+b[i+1:i+33].hex();i+=33;sid,off,n=struct.unpack_from('<IQI',b,i);i+=16;d=b[i:i+32];i+=32
  assert k not in seen and 0<=sid<len(seg)and 4<=off<=len(seg[sid][1])-n-4
  seen[k]=(sid,off,n,d)
 assert i==len(b)-32 and seen==keep
 return seen
def paths(td,seg):
 result=[]
 for i,(_,b)in enumerate(seg):
  p=td/f'segment-{i}';write_sync(p,b);result.append(p)
 return result
def punch(p,idx):
 # Only full aligned pages with no live bytes, never extending file.
 for a,b in idx:
  subprocess.run(['fallocate','--punch-hole','--keep-size','--offset',str(a),'--length',str(b-a),str(p)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.PIPE)
 with p.open('rb')as f:os.fsync(f.fileno())
def verify(paths,records):
 for k,(sid,off,n,dig)in records.items():
  with paths[sid].open('rb')as f:f.seek(off);b=f.read(n)
  assert hashlib.sha256(b).digest()==dig and b[:33]==keybytes(k)and struct.unpack_from('<I',b,33)[0]==n-37
def intervals(used,limit):
 ans=[];a=None
 for page in range(limit):
  if page not in used:
   if a is None:a=page
  elif a is not None:ans.append((a*P,page*P));a=None
 if a is not None:ans.append((a*P,limit*P))
 return ans
def run(seg,keep,td):
 ps=paths(td,seg);before=sum(blocks(p)for p in ps);logical=sum(p.stat().st_size for p in ps)
 used=[set()for _ in seg]
 for sid,off,n,dig in keep.values():used[sid].update(range(off//P,(off+n-1)//P+1))
 holes=0
 for i,p in enumerate(ps):
  a=intervals(used[i],p.stat().st_size//P)
  holes+=sum(b-a for a,b in a);punch(p,a)
  with p.open('rb')as f:
   for a,b in a:f.seek(a);assert f.read(b-a)==b'\0'*(b-a)
 desc=descriptor(seg,keep);dp=td/'live-map';write_sync(dp,desc);r=checkdesc(seg,keep,dp.read_bytes());verify(ps,r)
 after=sum(blocks(p)for p in ps);mapB=blocks(dp)
 # Separate compact rewrite uses same record bytes and independent checks,
 # not a native wire. Compact directory can be verified against copied records.
 cp=td/'compact';buf=bytearray(b'Z5CP');new={}
 for k,(sid,off,n,d)in sorted(keep.items()):
  a=len(buf);buf+=seg[sid][1][off:off+n];new[k]=(0,a,n,d)
 buf+=b'xxxx';write_sync(cp,buf);verify([cp],new)
 rewrite=blocks(cp);copyB=sum(v[2]for v in keep.values())
 return logical,before,holes,after,mapB,after+mapB,rewrite,copyB,max(logical,after)+mapB
for y in snap:
 seg,live=build(y['Files']);point=y['Pass'];last={}
 for i,e in enumerate(trace):
  if e['Pass']<=point and e['Act']in ('hit','miss','prepared-put'):last[chr(e['Kind'])+bytes(e['Key']).hex()]=i
 order=sorted(live,key=lambda k:(-last.get(k,-1),k))
 full=sum(v[2]for v in live.values())
 for frac in(.25,.5,.75,1):
  for mode in('recency','density'):
   ordered=order if mode=='recency'else sorted(live,key=lambda k:(live[k][2],-last.get(k,-1),k))
   budget=int(full*frac);used=0;keep={}
   for k in ordered:
    v=live[k]
    if used+v[2]<=budget:keep[k]=v;used+=v[2]
   # Own disposable ext4 files; actual st_blocks and actual hole punch.
   with tempfile.TemporaryDirectory(prefix='physical-',dir=out)as d:
    a=run(seg,keep,Path(d))
   print('pass',point,'fraction',frac,'mode',mode,'live',len(live),'retained',len(keep),'retainedPayload',used,'logical/before/holes/after/map/charge/rewrite/copy/maxLogicalCharge',*a,'exact',flush=True)
print('actual ext4 allocation, actual source metadata geometry; payload substitute; original native CRC format cannot be mutated')
