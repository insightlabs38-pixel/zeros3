"""Actual modern HDF5 group path resolution, compact continuation and dense managed heap."""
import pathlib,sys,hashlib,json,struct,math,itertools
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();UNDEF=(1<<64)-1
s=pathlib.Path('studies/4464/reference.py').read_text();exec(s[s.index('M=(1<<32)'):s.index('def parse(b):')])
def all_paths(b):
 def span(a,n):assert 0<=a<=len(b) and 0<=n<=len(b)-a;return b[a:a+n]
 def u(a,n):return int.from_bytes(span(a,n),'little')
 def checksum(a,n):assert lookup3(span(a,n))==u(a+n,4)
 assert span(0,8)==b'\x89HDF\r\n\x1a\n' and b[8] in (2,3) and b[9:11]==b'\x08\x08' and u(12,8)==0 and u(28,8)==len(b);checksum(0,44);rootid=u(36,8)
 usedGroups={};details=[]
 def messages(a):
  assert span(a,5)==b'OHDR\x02';flags=b[a+5];pos=a+6
  if flags&32:pos+=16
  if flags&16:pos+=4
  n=1<<(flags&3);size=u(pos,n);pos+=n;end=pos+size;span(pos,size);checksum(a,end-a);seen={a};m={};cont=[]
  def walk(pos,end):
   while end-pos>=4:
    ty=b[pos];sz=u(pos+1,2);fl=b[pos+3];hdr=6 if flags&4 else 4;assert pos+hdr+sz<=end;v=span(pos+hdr,sz)
    if ty==16:
     assert len(v)==16;off,length=struct.unpack('<QQ',v);assert off not in seen and length>=8;seen.add(off);assert span(off,4)==b'OCHK';checksum(off,length-4);cont.append(off);walk(off+4,off+length-4)
    elif ty:m.setdefault(ty,[]).append(v)
    pos+=hdr+sz
   assert not any(span(pos,end-pos))
  walk(pos,end);return m,cont
 def link(v):
  assert len(v)>=3 and v[0]==1;fl=v[1];n=1<<(fl&3);at=2;typ=0;order=None;encoding=0
  if fl&8:typ=v[at];at+=1
  if fl&4:order=int.from_bytes(v[at:at+8],'little');at+=8
  if fl&16:encoding=v[at];at+=1
  size=int.from_bytes(v[at:at+n],'little');at+=n;raw=v[at:at+size];at+=size;name=raw.decode('utf-8');assert len(raw)==size
  if typ==0:assert at+8==len(v);address=int.from_bytes(v[at:],'little');return dict(name=name,type=typ,address=address,order=order,encoding=encoding),raw
  assert typ==1;nval=int.from_bytes(v[at:at+2],'little');at+=2;assert at+nval==len(v);return dict(name=name,type=typ,target=v[at:].decode('utf-8').rstrip('\0'),order=order,encoding=encoding),raw
 def links(a):
  if a in usedGroups:return usedGroups[a]
  m,cont=messages(a);ls=[]
  for v in m.get(6,[]):ls.append(link(v)[0])
  info=m[2][0];assert info[0]==0;fl=info[1];p=2+8*bool(fl&1);ha,bt=struct.unpack_from('<QQ',info,p);crt=u(a,0) if not fl&2 else int.from_bytes(info[p+16:p+24],'little');blocks=[];indexN=0;indirectCount=0;indexDepths=[];indexCounts=[]
  if ha!=UNDEF:
   assert not ls and bt!=UNDEF;assert span(ha,5)==b'FRHP\0';checksum(ha,142);idlen=u(ha+5,2);assert u(ha+7,2)==0 and b[ha+9]==2;managed=u(ha+10,4);bits=u(ha+128,2);offn=(bits+7)//8;root=u(ha+132,8);rows=u(ha+140,2);w=u(ha+110,2);bs=u(ha+112,8);mx=u(ha+120,8);ln=idlen-1-offn;assert ln>0 and w>0 and bs>0;directRows=mx.bit_length()-bs.bit_length()+2
   def direct(off,logical,size):
    d=bytearray(span(off,size));assert d[:5]==b'FHDB\0' and int.from_bytes(d[5:13],'little')==ha and int.from_bytes(d[13:13+offn],'little')==logical;cs=13+offn;expected=int.from_bytes(d[cs:cs+4],'little');d[cs:cs+4]=b'\0'*4;assert lookup3(d)==expected,(off,expected,lookup3(d));blocks.append((logical,size,off,cs+4))
   indirectCount=0
   def indirect(off,logical,rn):
    nonlocal indirectCount
    indirectCount+=1;prefix=13+offn;assert span(off,5)==b'FHIB\0' and u(off+5,8)==ha and u(off+13,offn)==logical;checksum(off,prefix+rn*w*8);lo=logical
    for row in range(rn):
     size=bs<<max(0,row-1)
     for j in range(w):
      child=u(off+prefix+8*(row*w+j),8)
      if child==UNDEF:continue
      if row<directRows:direct(child,lo+j*size,size)
      else:
       assert size%(w*bs)==0;rr=(size//(w*bs)).bit_length();assert w*bs*(1<<(rr-1))==size;indirect(child,lo+j*size,rr)
     lo+=w*size
   if rows==0:direct(root,0,bs)
   else:indirect(root,0,rows)
   indexDepths=[];indexCounts=[]
   def index(addr,typ):
    assert span(addr,6)==b'BTHD\0'+bytes([typ]);checksum(addr,34);ns=u(addr+6,4);rs=u(addr+10,2);dep=u(addr+12,2);ptr=u(addr+16,8);n=u(addr+24,2);total=u(addr+26,8);assert rs==idlen+(4 if typ==5 else 8)
    cap=[(ns-10)//rs];tot=[cap[0]];nw=max(1,(cap[0].bit_length()+7)//8);ps=[0];tw=[0]
    for level in range(1,dep+1):
     t=0 if level==1 else max(1,(tot[-1].bit_length()+7)//8);p=8+nw+t;c=(ns-10-p)//(rs+p);cap.append(c);tot.append(c+(c+1)*tot[-1]);ps.append(p);tw.append(t)
    seen=set();out=[]
    def walk(off,n,level,want):
     assert off not in seen and 0<n<=cap[level];seen.add(off);assert span(off,6)==(b'BTLF' if level==0 else b'BTIN')+b'\0'+bytes([typ]);length=6+n*rs+(n+1)*ps[level] if level else 6+n*rs;checksum(off,length);start=len(out)
     for i in range(n):out.append(span(off+6+i*rs,rs))
     if level:
      z=off+6+n*rs
      for i in range(n+1):
       x=z+i*ps[level];ch=u(x,8);nc=u(x+8,nw);tc=nc if tw[level]==0 else u(x+8+nw,tw[level]);walk(ch,nc,level-1,tc)
     assert len(out)-start==want
    walk(ptr,n,dep,total);indexDepths.append(dep);indexCounts.append(len(seen));return out
   record=index(bt,5);indexN=len(record);ids=set()
   for r in record:
    hid=r[4:];assert hid[0]==0;ho=int.from_bytes(hid[1:1+offn],'little');sz=int.from_bytes(hid[1+offn:],'little');assert 0<sz<=managed;hits=[(o,s,p,hdr) for o,s,p,hdr in blocks if o+hdr<=ho and ho+sz<=o+s];assert len(hits)==1;logical,size,phys,hdr=hits[0];l,raw=link(span(phys+ho-logical,sz));assert lookup3(raw)==int.from_bytes(r[:4],'little');ls.append(l);ids.add(hid)
   if fl&2:
    cr=index(crt,6);assert {r[8:] for r in cr}==ids;assert sorted(int.from_bytes(r[:8],'little') for r in cr)==sorted(l['order'] for l in ls)
  ls.sort(key=lambda l:l['name']);assert len({l['name'] for l in ls})==len(ls);usedGroups[a]=ls;details.append(dict(objectHeader=a,continuations=cont,dense=ha!=UNDEF,links=ls,heapBlocks=len(blocks),nameIndexRecords=indexN,creationIndex=bool(fl&2),heapIndirect=indirectCount,indexDepths=indexDepths,indexNodes=indexCounts))
  return ls
 def resolve(path):
  a=rootid
  for part in path.split('/'):
   match=[l for l in links(a) if l['name']==part];assert len(match)==1;assert match[0]['type']==0;a=match[0]['address']
  return a
 def dataset(path):
  ds=resolve(path);m,_=messages(ds);m={k:v[0] for k,v in m.items()};d=m[1];rank=d[1];shape=list(struct.unpack_from('<'+'Q'*rank,d,4));layout=m[8];n=layout[4];dims=[int.from_bytes(layout[5+i*n:5+(i+1)*n],'little') for i in range(rank+1)];chunk=dims[:-1];elem=dims[-1];idx=layout[5+(rank+1)*n];assert idx==3;tail=layout[6+(rank+1)*n:];f=m[11];assert f[:2]==b'\x02\x01';params=list(struct.unpack_from('<IIII',f,8))
  coords=list(itertools.product(*[range(0,n,k) for n,k in zip(shape,chunk)]));a=int.from_bytes(tail[1:],'little');assert span(a,6)==b'FAHD\0\x01';es=b[a+6];n=u(a+8,8);data=u(a+16,8);checksum(a,24);assert n==len(coords) and span(data,6)==b'FADB\0\x01' and u(data+6,8)==a;checksum(data,14+n*es);chunks=[]
  for i,c in enumerate(coords):
   off=data+14+i*es;address=u(off,8);sz=u(off+8,es-12);mask=u(off+es-4,4);assert address!=UNDEF and sz>0
   chunks.append(dict(coordinates=list(c),offset=address,wireBytes=sz,wireSHA=sha(span(address,sz)),mask=mask))
  return dict(path=path,objectHeader=ds,shape=shape,chunk=chunk,bits=elem*8,params=params,chunks=chunks)
 return dataset,resolve,details,links,rootid

collision=json.load(open("studies/4480/out/collision.json"));assert all(lookup3(n.encode())==collision["hash"] for n in collision["names"])
rows=[]
for q in json.load(open('studies/4480/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];dataset,resolve,details,links,rootid=all_paths(b);group=resolve('observations');ls=links(group);lm={l['name']:l for l in ls};targets=[]
 for d in q['targets']:
  v=dataset('observations/'+d['name']);assert v['chunks'][0]['offset']==d['offset'] and v['chunks'][0]['wireSHA']==d['wireSHA'];targets.append(v['objectHeader'])
 for a in q['aliases']:assert lm[a['name']]['type']==0 and lm[a['name']]['address']==targets[a['target']]
 assert len(lm)==len(q['targets'])+len(q['aliases']);assert sha('\0'.join(sorted(lm,key=lambda s:s.encode())).encode())==q['nameSHA'];assert sha('\0'.join(l['name'] for l in sorted(ls,key=lambda l:l['order'])).encode())==q['creationSHA']
 assert lm[collision["names"][0]]["address"]!=lm[collision["names"][1]]["address"];dd=next(d for d in details if d['objectHeader']==group);dd.pop('links')
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],group=group,targets=targets,links=len(ls),**{k:v for k,v in dd.items() if k!='objectHeader'},nameSHA=q['nameSHA'],creationSHA=q['creationSHA'],collision=collision,collisionTargets=[lm[n]["address"] for n in collision["names"]]));print(q['file'],len(ls),dd['indexDepths'],dd['indexNodes'],dd['heapBlocks'],dd['heapIndirect'],file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),links=sum(r['links'] for r in rows)),separators=(',',':')))
