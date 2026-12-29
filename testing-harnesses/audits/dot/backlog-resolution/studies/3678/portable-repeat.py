from pathlib import Path
import hashlib,json,struct,bisect,sys
src=Path('/tmp/zs-base235/zeros3.go').read_text()
assert hashlib.sha256(src.encode()).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
py=src.split('const archiveReader = `',1)[1].split('`',1)[0]
ns={'__name__':'zeros3_portable_reference'};exec(py,ns)
Reader=ns['Reader'];old_flatten=ns['flatten']
a=py.index('def flatten(rows):');z=py.index('\ndef ',a+1);f=py[a:z]
assert f.count('len(r) == 4')==2
exec(f.replace('def flatten(rows):','def flatten_repeat(rows):',1).replace('len(r) == 4','(len(r) == 4 or (len(r) == 6 and r[2] == "w"))'),ns)
flatten=ns['flatten_repeat']
assert 'set(self.head["features"]) - {"woven", "history", "treemeta", "settings"}' in py
class Archive:
 def __init__(self):self.records=[];self.ids={};self.reads=0
 def add(self,b):
  h=hashlib.sha256(b).digest()
  if h not in self.ids:self.ids[h]=len(self.records);self.records.append(b)
  return self.ids[h]
 def record(self,n):self.reads+=1;return self.records[n]
 def rec(self,n):b=self.records[n];return(hashlib.sha256(b).digest(),len(b),1,0)
def parse(w):
 magic,major,minor,fh,ch,bs,n,nc,crc=struct.unpack_from('<IHHHHIIII',w);assert magic==0xed26ff3a and major==1 and bs==4096
 p=fh;pos=0;out=[]
 for _ in range(nc):
  typ,res,count,size=struct.unpack_from('<HHII',w,p);data=w[p+ch:p+size];p+=size
  if typ==0xcac4:assert count==0 and len(data)==4;continue
  end=pos+count*bs
  if typ==0xcac1:assert len(data)==count*bs
  elif typ==0xcac2:assert len(data)==4
  elif typ==0xcac3:assert not data
  else:raise AssertionError(typ)
  if out and typ==0xcac2 and out[-1][0]==typ and out[-1][2]==pos and out[-1][3]==data:out[-1]=(typ,out[-1][1],end,data)
  else:out.append((typ,pos,end,data))
  pos=end
 assert pos==n*bs and p==len(w)
 return n*bs,out
def expected(spans,off,n):
 out=bytearray(n)
 for typ,lo,hi,data in spans:
  a,b=max(lo,off),min(hi,off+n)
  if a>=b:continue
  if typ==0xcac1:out[a-off:b-off]=data[a-lo:b-lo]
  elif typ==0xcac2:
   k=a-lo;out[a-off:b-off]=(data*((b-a+7)//4))[k%4:k%4+b-a]
 return bytes(out)
def fast_repeat(rd,a,row,lo,hi):
 off,n,key,at,lanes,src=row
 assert key=='w' and len(lanes)==1 and len(src)==3
 run,stride,start=lanes[0];rec,skip,size=src
 assert run>0 and stride==0 and start==0 and run==size and skip>=0 and off>=0 and n>=0 and at>=0
 lo,hi=max(lo,off),min(hi,off+n)
 if hi<=lo:return
 body=rd.data(a,rec)[skip:skip+size];assert len(body)==size
 while lo<hi:
  k=(at+lo-off)%run;take=min(hi-lo,1<<20)
  data=(body*((take+k+run-1)//run))[k:k+take];assert len(data)==take
  yield lo,data;lo+=take
def select(rd,flat,lo,n,fast=True):
 b=bytearray(n)
 for a,end,arc,row in flat:
  if a>=lo+n or end<=lo:continue
  seq=fast_repeat(rd,arc,row,max(a,lo),min(end,lo+n)) if len(row)==6 and fast else rd.range(arc,row,max(a,lo),min(end,lo+n))
  for pos,data in seq:b[pos-lo:pos-lo+len(data)]=data
 return bytes(b)
def hash_map(rd,flat,size):
 h=hashlib.sha256();z=bytes(1<<20);pos=0
 for start,end,a,r in flat:
  while pos<start:k=min(start-pos,len(z));h.update(z[:k]);pos+=k
  seq=fast_repeat(rd,a,r,start,end) if len(r)==6 else rd.range(a,r,start,end)
  for off,b in seq:assert pos==off;h.update(b);pos+=len(b)
 while pos<size:k=min(size-pos,len(z));h.update(z[:k]);pos+=k
 return h.hexdigest()
for p in json.load(open('studies/3654/out/producer.json')):
 w=Path(p['path']).read_bytes();assert hashlib.sha256(w).hexdigest()==p['wire_sha']
 size,spans=parse(w);assert size==p['logical'];ar=Archive();rd=Reader.__new__(Reader);rd.number=lambda a,n:(a,n)
 rows=[];legacy_rows=0
 for typ,a,b,data in spans:
  if typ==0xcac1:
   rec=ar.add(data);rows.append((ar,[a,b-a,rec,0]));legacy_rows+=1
  elif typ==0xcac2 and data!=bytes(4):
   body=data*(65536//4);rec=ar.add(body)
   rows.append((ar,[a,b-a,'w',0,[[len(body),0,0]],[rec,0,len(body)]]));legacy_rows+=(b-a+len(body)-1)//len(body)
  elif typ==0xcac2:rows.append((ar,[a,b-a,None]));legacy_rows+=1
  else:rows.append((ar,[a,b-a]));legacy_rows+=1
 flat=flatten(rows);old=old_flatten(rows)
 assert len(old)<len(flat),'old woven volume omission boundary'
 selected=0
 for typ,a,b,data in spans:
  for off in [max(0,a-17),a,max(a,b-13),min(size-1,a+32769)]:
   n=min(8193,size-off);want=expected(spans,off,n);assert select(rd,flat,off,n)==want,(p['name'],off);selected+=1
 if p['external_full']:
  assert hash_map(rd,flat,size)==p['expected_full_sha']
  for a,end,arc,r in flat:
   if len(r)==6:
    h=hashlib.sha256()
    for off,b in rd.woven(arc,r):h.update(b)
    oracle=hashlib.sha256()
    for off in range(a,end,1<<20):oracle.update(expected(spans,off,min(1<<20,end-off)))
    assert h.digest()==oracle.digest()
 # Actual selected clipped overlay and hole on repeated source: later rows replace clipped interval without destructive changes.
 span=next(s for s in spans if s[0]==0xcac2 and s[3]!=bytes(4));off=span[1]+4093
 patch=b'actual repeat overlap control'*149;rec=ar.add(patch)
 edited=flatten(rows+[(ar,[off,len(patch),rec,0]),(ar,[off+17,29])])
 want=bytearray(expected(spans,off-20,len(patch)+40));want[20:20+len(patch)]=patch;want[37:66]=bytes(29)
 assert select(rd,edited,off-20,len(want))==want
 print(json.dumps(dict(name=p['name'],source_sha=p['wire_sha'],logical=size,compact_rows=len(rows),legacy_occurrence_row_projection=legacy_rows,physical_unique_records=len(ar.records),selected=selected,medium_full_sha=p['expected_full_sha'] if p['external_full'] else None,old_volume_omits_woven=True,actual_clipped_overlay_exact=True)))
