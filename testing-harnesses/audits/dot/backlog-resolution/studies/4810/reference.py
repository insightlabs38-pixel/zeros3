"""Lossless original relation snapshots: fixed-size CAS vs bounded same-offset XOR."""
import pathlib,sys,json,hashlib,zlib,struct,collections
root=pathlib.Path(sys.argv[1]);sha=lambda p:hashlib.sha256(p).digest();manifest=json.load(open('studies/4792/out/source.json'));sources=[]
for a in manifest:
 d=root/a['stage'];files={}
 for f in a['files']:
  if not f['file'].endswith('.bin'):continue
  p=(d/f['file']).read_bytes();assert sha(p).hex()==f['sourceSHA'];files[f['file']]=p
 sources.append((a['stage'],files))
# Exact wire for each record: digest32, codec1, payload length4, optional base id32,
# then payload. Manifest cost identical (32 bytes per occurrence and file metadata).
# Candidate fixed before examining the holdout: >=64 bytes and >=15% savings, depth1.
def run(unit,delta):
 db={};prev={};out=[];depth={};decoded={};allref=0;manifestBytes=0
 def packed(p):return min([(0,p),(1,zlib.compress(p,6))],key=lambda x:len(x[1]))
 def get(h):
  rec=db[h];codec,p,base=rec
  if codec==0:return p
  b=zlib.decompress(p)
  if codec==1:return b
  q=get(base);assert len(q)==len(b);return bytes(x^y for x,y in zip(q,b))
 def readcost(h):
  c,p,b=db[h]
  return 37+len(p)+(32+readcost(b) if c==2 else 0)
 for stage,files in sources:
  old=db.copy();m=dict(stage=stage,raw=0,occurrences=0,unique=0,reuse=0,delta=0,recordBytes=0,manifestBytes=0,selectedBytes=0,selectedReadCost=0,selectedReads=0,byFile={});now={}
  for name,p in sorted(files.items()):
   recon=bytearray();f=collections.Counter();m['raw']+=len(p)
   for i in range(0,len(p),unit):
    b=p[i:i+unit];h=sha(b);pos=(name,i);now[pos]=h;m['occurrences']+=1;m['manifestBytes']+=32
    if h in db:m['reuse']+=1;f['reuse']+=1
    else:
     codec,payload=packed(b);base=None
     if delta and (pkey:=prev.get(pos)) in old and depth[pkey]==0:
      q=get(pkey)
      if len(q)==len(b):
       xor=zlib.compress(bytes(x^y for x,y in zip(q,b)),6);saved=len(payload)-len(xor)-32
       if saved>=64 and saved*100>=15*(37+len(payload)):codec,payload,base=2,xor,pkey;m['delta']+=1;f['delta']+=1
     db[h]=(codec,payload,base);depth[h]=int(codec==2);m['unique']+=1;f['unique']+=1;m['recordBytes']+=37+len(payload)+(32 if base else 0)
    q=get(h);assert q==b;recon+=q
    # Every 7th occurrence, independently replay 4 KiB selected reads.
    if (i//unit)%7==0:
     n=min(4096,len(b));s=(len(b)-n)//2;assert q[s:s+n]==b[s:s+n];m['selectedReads']+=1;m['selectedBytes']+=n;m['selectedReadCost']+=readcost(h)
   assert sha(recon)==sha(p);m['byFile'][name]=dict(f)
  prev=now;out.append(m)
 return dict(unit=unit,delta=delta,stages=out,recordBytes=sum(x['recordBytes'] for x in out),manifestBytes=sum(x['manifestBytes'] for x in out),raw=sum(x['raw'] for x in out),selectedReadCost=sum(x['selectedReadCost'] for x in out))
print(json.dumps([run(u,d) for u in (4096,8192,16384,65536) for d in (False,True)],separators=(',',':')))
