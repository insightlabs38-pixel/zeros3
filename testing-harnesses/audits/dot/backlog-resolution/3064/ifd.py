import pathlib,struct,sys,json,hashlib
WIDTH={1:1,2:1,3:2,4:4,5:8,6:1,7:1,8:2,9:4,10:8,11:4,12:8,13:4,16:8,17:8,18:8}
def sha(b):return hashlib.sha256(b).hexdigest()
def parse(b):
 order={b'II':'<',b'MM':'>'}[b[:2]];magic=struct.unpack_from(order+'H',b,2)[0];big=magic==43;assert magic in (42,43);head=16 if big else 8
 if big:assert struct.unpack_from(order+'HH',b,4)==(8,0)
 off=struct.unpack_from(order+('Q' if big else 'I'),b,8 if big else 4)[0];ifds=[];seen=set();pending=[off]
 while pending:
  off=pending.pop(0)
  if off==0:continue
  assert off not in seen and off<len(b);seen.add(off);n=struct.unpack_from(order+('Q' if big else 'H'),b,off)[0];pos=off+(8 if big else 2);entry=20 if big else 12;inline=8 if big else 4;assert n<1000 and pos+n*entry+inline<=len(b);tags={}
  for i in range(n):
   start=pos+i*entry;tag,typ,count=struct.unpack_from(order+('HHQ' if big else 'HHI'),b,start);assert typ in WIDTH and tag not in tags;length=WIDTH[typ]*count;stored=start+(12 if big else 8);dataoff=stored if length<=inline else struct.unpack_from(order+('Q' if big else 'I'),b,stored)[0];assert dataoff<=len(b) and length<=len(b)-dataoff;raw=b[dataoff:dataoff+length];fmt={1:'B',3:'H',4:'I',6:'b',8:'h',9:'i',13:'I',16:'Q',17:'q',18:'Q'}.get(typ);vals=list(struct.unpack(order+fmt*count,raw)) if fmt else None;tags[tag]=dict(type=typ,count=count,offset=dataoff,length=length,values=vals,sha=sha(raw))
  nextoff=struct.unpack_from(order+('Q' if big else 'I'),b,pos+n*entry)[0];ifds.append(dict(offset=off,next=nextoff,tags=tags,ifd_bytes=pos+n*entry+inline-off));pending.extend([nextoff]+(tags[330]['values'] if 330 in tags else []))
 return order,big,head,ifds
if __name__=='__main__':
 root=pathlib.Path(sys.argv[1]);out=[]
 for f in sorted(root.glob('*.tif')):
  b=f.read_bytes();order,big,head,ifs=parse(b);rows=[]
  for d in ifs:
   t=d['tags'];sel={k:t[k]['values'] for k in (254,256,257,258,259,262,266,277,284,317,322,323,339) if k in t};rows.append(dict(offset=d['offset'],next=d['next'],ifd_bytes=d['ifd_bytes'],tags=sel,tiles=len(t.get(324,{}).get('values',[])),first_tile=min(t.get(324,{}).get('values',[0])),last_tile=max(t.get(324,{}).get('values',[0]))))
  out.append(dict(file=f.name,order=order,bigtiff=big,header_hex=b[head:min(ifs[0]['offset'],head+300)].hex(),ifds=rows))
 print(json.dumps(out,indent=2))
