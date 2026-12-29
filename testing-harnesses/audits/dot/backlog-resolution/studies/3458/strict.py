import pathlib,sys,json,struct,hashlib,ctypes
# Independent raw parser defined in separately authored 3457 reference.
p=pathlib.Path(__file__).resolve().parent.parent/'3457/inspect.py'
exec(compile(p.read_text().split("p=root/'legacy-1.img'")[0],str(p),'exec'))
x=Legacy(root/'legacy-1.img');x.report()
def decode(raw,want):
 out=bytearray();i=0;seq=0
 def ext(n):
  nonlocal i
  if n<15:return n
  while True:
   z=raw[i];i+=1;n+=z
   if z!=255:return n
 while len(out)<want:
  token=raw[i];i+=1;lit=ext(token>>4);assert lit<=len(raw)-i and lit<=want-len(out)
  out.extend(raw[i:i+lit]);i+=lit;seq+=1
  if len(out)==want:assert token&15==0;return bytes(out),i,seq
  assert i+2<=len(raw);off=struct.unpack_from('<H',raw,i)[0];i+=2;length=ext(token&15)+4
  assert 0<off<=len(out)and length<=want-len(out)
  for _ in range(length):out.append(out[-off])
  assert len(out)<want
 raise AssertionError('invalid termination')
rows=[];seen=set()
for nid,spans in x.clusters.items():
 for a in spans:
  if a['kind']!=1:continue
  key=(a['physical'],a['length'])
  if key in seen:continue
  seen.add(key);raw=x.rd(a['physical'],a['encoded']);b,consumed,seq=decode(raw,a['length']);buf=ctypes.create_string_buffer(a['length']);got=dec(raw,buf,len(raw),a['length'],a['length']);assert got==len(b) and buf.raw==b
  rows.append(dict(physical=a['physical'],encoded=a['encoded'],decoded=a['length'],consumed=consumed,sequences=seq,nonzero_unused=sum(q!=0 for q in raw[consumed:]),sha=sha(b)))
print(json.dumps(dict(pclusters=len(rows),max_output=max(a['decoded']for a in rows),min_consumed=min(a['consumed']for a in rows),max_consumed=max(a['consumed']for a in rows),nonzero_unused=sum(a['nonzero_unused']for a in rows),rows=rows),indent=2))
