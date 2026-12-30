"""Actual HDF5 extensible-array direct/secondary/paged index independent physical proof."""
import pathlib,sys,hashlib,json,struct,math,itertools
roots={4463:pathlib.Path(sys.argv[1]),4471:pathlib.Path(sys.argv[2])};sha=lambda b:hashlib.sha256(b).hexdigest();UNDEF=(1<<64)-1
s=pathlib.Path('studies/4464/reference.py').read_text();exec(s[s.index('M=(1<<32)'):s.index('rows=[]\nfor q in')])
rows=[]
for study,root in roots.items():
 for q in json.load(open(f'studies/{study}/out/result.json'))['rows']:
  if q['indexType']!=4:continue
  b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];meta=parse(b);a=meta['indexAddr'];assert b[a:a+6]==b'EAHD\0\x01'
  def u(a,n):return int.from_bytes(b[a:a+n],'little')
  def proof(a,n):assert a>=0 and a+n+4<=len(b) and lookup3(b[a:a+n])==u(a+n,4),(q['file'],a,n)
  proof(a,68);es,maxbits,idxElems,minElems,minPtrs,pagebits=b[a+6:a+12];secN,dataN,maxSet,nreal,ib=u(a+12,8),u(a+28,8),u(a+44,8),u(a+52,8),u(a+60,8)
  assert es>=13 and es<=20 and minElems>0 and minElems&(minElems-1)==0 and minPtrs>0 and minPtrs&(minPtrs-1)==0 and maxbits>0;ns=1+maxbits-(minElems.bit_length()-1);first=2*(minPtrs.bit_length()-1);assert first<=ns
  groups=[];start=globalidx=0
  for j in range(ns):
   nd=1<<(j//2);ne=minElems<<((j+1)//2);groups.append((start,globalidx,nd,ne));start+=nd*ne;globalidx+=nd
  direct=sum(g[2] for g in groups[:first]);secondary=ns-first;ard=(maxbits+7)//8;pageElems=1<<pagebits
  assert b[ib:ib+6]==b'EAIB\0\x01' and u(ib+6,8)==a;iblen=14+idxElems*es+8*(direct+secondary);proof(ib,iblen);metaBytes=72+iblen+4;nodes=[dict(kind='header',address=a,bytes=72),dict(kind='index',address=ib,bytes=iblen+4)]
  unlim=meta['maxdims'].index(UNDEF);assert meta['maxdims'].count(UNDEF)==1;grid=[(n+k-1)//k for n,k in zip(meta['shape'],meta['chunk'])];logical=math.prod(grid);assert maxSet<=logical
  records=[];seen={a,ib};secSeen=0;dataSeen=0;pagesSeen=0
  def add(ord,loc):
   address=u(loc,8);size=u(loc+8,es-12);mask=u(loc+es-4,4)
   if address==UNDEF:assert size==0 and mask==0;return
   assert 0<=ord<logical and 0<size<=len(b)-address and mask in (0,1);co=divmod(ord,grid[1-unlim]);coords=[0,0];coords[unlim]=co[0]*meta['chunk'][unlim];coords[1-unlim]=co[1]*meta['chunk'][1-unlim];records.append(dict(coordinates=coords,offset=address,wireBytes=size,wireSHA=sha(b[address:address+size]),mask=mask))
  for i in range(idxElems):add(i,ib+14+i*es)
  po=ib+14+idxElems*es
  def block(addr,ne,storedOff,ordinal,bitmap=None,bitstart=0):
   global metaBytes,dataSeen,pagesSeen
   assert addr not in seen;seen.add(addr);dataSeen+=1;prefix=14+ard;assert b[addr:addr+6]==b'EADB\0\x01' and u(addr+6,8)==a and u(addr+14,ard)==storedOff,(q['file'],addr,storedOff,u(addr+14,ard))
   if ne<=pageElems:
    length=prefix+ne*es;proof(addr,length);metaBytes+=length+4;nodes.append(dict(kind='data',address=addr,bytes=length+4))
    for i in range(ne):add(ordinal+i,addr+prefix+i*es)
   else:
    assert bitmap is not None and ne%pageElems==0;proof(addr,prefix);metaBytes+=prefix+4;nodes.append(dict(kind='data-prefix',address=addr,bytes=prefix+4))
    for pg in range(ne//pageElems):
     bit=bitstart+pg
     if not bitmap[bit//8]&(128>>(bit%8)):continue
     p=addr+prefix+4+pg*(pageElems*es+4);proof(p,pageElems*es);metaBytes+=pageElems*es+4;pagesSeen+=1;nodes.append(dict(kind='page',address=p,bytes=pageElems*es+4))
     for i in range(pageElems):add(ordinal+pg*pageElems+i,p+i*es)
  for start,j,nd,ne in groups[:first]:
   for k in range(nd):
    addr=u(po+(j+k)*8,8)
    if addr==UNDEF:continue
    block(addr,ne,start+(j+k)*ne,idxElems+start+k*ne)
  for sn,(start,j,nd,ne) in enumerate(groups[first:]):
   addr=u(po+(direct+sn)*8,8)
   if addr==UNDEF:continue
   assert addr not in seen;seen.add(addr);secSeen+=1;prefix=14+ard;assert b[addr:addr+6]==b'EASB\0\x01' and u(addr+6,8)==a and u(addr+14,ard)==start
   npages=ne//pageElems if ne>pageElems else 0;bitmapLen=nd*((npages+7)//8);bitmap=b[addr+prefix:addr+prefix+bitmapLen];length=prefix+bitmapLen+nd*8;proof(addr,length);metaBytes+=length+4;nodes.append(dict(kind='secondary',address=addr,bytes=length+4))
   for k in range(nd):
    daddr=u(addr+prefix+bitmapLen+k*8,8)
    if daddr==UNDEF:continue
    block(daddr,ne,start+k*ne,idxElems+start+k*ne,bitmap,k*npages)
  assert secSeen==secN and dataSeen==dataN,(q['file'],secSeen,secN,dataSeen,dataN)
  records.sort(key=lambda c:c['coordinates']);expect=[{k:c[k] for k in ('coordinates','offset','wireBytes','wireSHA','mask')} for c in q['chunks']];assert records==expect,(q['file'],records,expect)
  rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],sourceStudy=study,logical=logical,unlimited=unlim,metadataBytes=metaBytes,secondaryBlocks=secSeen,dataBlocks=dataSeen,pages=pagesSeen,nodes=nodes,chunks=records));print(q['file'],logical,len(records),secSeen,dataSeen,pagesSeen,file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks'])),separators=(',',':')))
