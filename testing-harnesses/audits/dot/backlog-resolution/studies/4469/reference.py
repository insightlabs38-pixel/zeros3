"""Modern HDF5 B-tree2 filtered raw chunk tree, physical depth0/1/2 exact reference."""
import pathlib,sys,hashlib,json,struct,math,itertools
roots={4463:pathlib.Path(sys.argv[1]),4468:pathlib.Path(sys.argv[2])};sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4464/reference.py').read_text();exec(s[s.index('M=(1<<32)'):s.index('rows=[]\nfor q in')])
rows=[]
for study,root in roots.items():
 for q in json.load(open(f'studies/{study}/out/result.json'))['rows']:
  if q['indexType']!=5:continue
  b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];meta=parse(b);a=meta['indexAddr'];assert b[a:a+6]==b'BTHD\0\x0b';assert lookup3(b[a:a+34])==int.from_bytes(b[a+34:a+38],'little')
  nsize,rsize,depth=struct.unpack_from('<IHH',b,a+6);ptr=int.from_bytes(b[a+16:a+24],'little');nr=int.from_bytes(b[a+24:a+26],'little');total=int.from_bytes(b[a+26:a+34],'little');rank=len(meta['shape']);sizebytes=rsize-8-4-8*rank;assert 1<=sizebytes<=8
  cap=[(nsize-10)//rsize];tot=[cap[0]];nbytes=max(1,(cap[0].bit_length()+7)//8);pbytes=[0];tbytes=[0]
  for level in range(1,depth+1):
   tb=0 if level==1 else max(1,(tot[level-1].bit_length()+7)//8);p=8+nbytes+tb;c=(nsize-10-p)//(rsize+p);cap.append(c);tot.append(c+(c+1)*tot[level-1]);pbytes.append(p);tbytes.append(tb)
  seen=set();records=[];nodes=[];metaBytes=38
  def walk(addr,nr,level,expectedTotal):
   global metaBytes
   assert addr not in seen and 0<nr<=cap[level] and addr+nsize<=len(b);seen.add(addr);assert b[addr:addr+6]==(b'BTLF' if level==0 else b'BTIN')+b'\0\x0b'
   length=6+nr*rsize+(nr+1)*pbytes[level] if level else 6+nr*rsize
   assert lookup3(b[addr:addr+length])==int.from_bytes(b[addr+length:addr+length+4],'little');metaBytes+=length+4;nodes.append(dict(address=addr,level=level,records=nr,bytes=length+4))
   start=len(records)
   for j in range(nr):
    p=addr+6+j*rsize;off=int.from_bytes(b[p:p+8],'little');sz=int.from_bytes(b[p+8:p+8+sizebytes],'little');mask=int.from_bytes(b[p+8+sizebytes:p+12+sizebytes],'little');xy=list(struct.unpack_from('<'+'Q'*rank,b,p+12+sizebytes));coord=[k*x for k,x in zip(meta['chunk'],xy)];assert all(x<n for x,n in zip(coord,meta['shape'])) and sz>0 and off+sz<=len(b) and mask in (0,1)
    records.append(dict(coordinates=coord,offset=off,wireBytes=sz,wireSHA=sha(b[off:off+sz]),mask=mask))
   if level:
    startp=addr+6+nr*rsize
    for j in range(nr+1):
     x=startp+j*pbytes[level];ch=int.from_bytes(b[x:x+8],'little');n=int.from_bytes(b[x+8:x+8+nbytes],'little');tc=n if not tbytes[level] else int.from_bytes(b[x+8+nbytes:x+pbytes[level]],'little');walk(ch,n,level-1,tc)
   assert len(records)-start==expectedTotal,(addr,nr,level,expectedTotal,len(records)-start)
  walk(ptr,nr,depth,total);records.sort(key=lambda c:c['coordinates']);assert records==q['chunks'];assert len(records)==total
  rows.append(dict(file=q['file'],sourceStudy=study,fileSHA=q['fileSHA'],depth=depth,root=ptr,recordSize=rsize,nodeSize=nsize,capacity=cap,totalCapacity=tot,nodes=nodes,metadataBytes=metaBytes,chunks=records));print(q['file'],depth,len(nodes),len(records),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,files=len(rows),chunks=sum(len(r['chunks']) for r in rows),wireBytes=sum(c['wireBytes'] for r in rows for c in r['chunks']),nodes=sum(len(r['nodes']) for r in rows),maxDepth=max(r['depth'] for r in rows)),separators=(',',':')))
