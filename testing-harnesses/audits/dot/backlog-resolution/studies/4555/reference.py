"""Independent NTFS selected MFT record and named stream proof from actual retained images."""
import pathlib,sys,json,hashlib,struct,gzip
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for q in json.load(open('studies/4554/out/result.json'))['rows']:
 p=root/q['file'];b=p.read_bytes();assert sha(b)==q['fileSHA'];sector=struct.unpack_from('<H',b,11)[0];cluster=sector*b[13];mft,mirror=struct.unpack_from('<QQ',b,48);rec=struct.unpack_from('b',b,64)[0];recordBytes=1<<-rec if rec<0 else rec*cluster
 assert b[3:11]==b'NTFS    ' and b[510:512]==b'\x55\xaa' and cluster==q.get('cluster',cluster) and recordBytes in (1024,4096);assert b[-sector:][:84]==b[:84]
 def fix(raw):
  assert len(raw)==recordBytes and raw[:4]==b'FILE';a,n=struct.unpack_from('<HH',raw,4);assert n==1+recordBytes//512 and a+2*n<=len(raw);z=bytearray(raw)
  for i in range(1,n):
   end=i*512-2;assert raw[end:end+2]==raw[a:a+2];z[end:end+2]=raw[a+2*i:a+2*i+2]
  return bytes(z)
 def attrs(record):
  at=struct.unpack_from('<H',record,20)[0];used=struct.unpack_from('<I',record,24)[0];assert 24<=at<used<=len(record);out=[]
  while at+4<=used:
   typ=struct.unpack_from('<I',record,at)[0]
   if typ==0xffffffff:break
   assert at+16<=used;length=struct.unpack_from('<I',record,at+4)[0];v=record[at:at+length];assert length>=24 and length%8==0 and at+length<=used;nr,nl,no,flags,aid=struct.unpack_from('<BBHHH',v,8);assert nr in (0,1) and (nl==0 or no>=16 and no+2*nl<=len(v));name=v[no:no+2*nl].decode('utf-16le') if nl else ''
   if nr:
    assert len(v)>=64;lo,hi,ro=struct.unpack_from('<QQH',v,16);alloc,size,init=struct.unpack_from('<QQQ',v,40);assert lo==0 and ro>=64 and ro<len(v) and init<=size;pos=ro;logical=0;lcn=0;runs=[]
    while v[pos]:
     h=v[pos];pos+=1;nl,ol=h&15,h>>4;assert 0<nl<=8 and ol<=8 and pos+nl+ol<=len(v);n=int.from_bytes(v[pos:pos+nl],'little');pos+=nl;assert n>0
     if ol:lcn+=int.from_bytes(v[pos:pos+ol],'little',signed=True);assert lcn>=0 and (lcn+n)*cluster<=len(b);off=lcn*cluster
     else:off=None
     pos+=ol;runs.append(dict(logical=logical*cluster,offset=off,bytes=n*cluster));logical+=n
    assert logical==hi+1 and size<=logical*cluster
    out.append(dict(typ=typ,name=name,flags=flags,aid=aid,nonresident=True,size=size,init=init,runs=runs))
   else:
    n,o=struct.unpack_from('<IH',v,16);assert o>=24 and o+n<=len(v);out.append(dict(typ=typ,name=name,flags=flags,aid=aid,nonresident=False,size=n,offset=at+o,value=v[o:o+n]))
   at+=length
  return out
 def stream(a,lo,n):
  assert 0<=lo<=a['size'] and 0<=n<=a['size']-lo
  if not a['nonresident']:return a['value'][lo:lo+n]
  out=bytearray(n)
  for run in a['runs']:
   x=max(lo,run['logical']);z=min(lo+n,run['logical']+run['bytes'],a['init'])
   if z>x and run['offset'] is not None:off=run['offset']+x-run['logical'];out[x-lo:z-lo]=b[off:off+z-x]
  return bytes(out)
 raw=b[mft*cluster:mft*cluster+recordBytes];mftrec=fix(raw);ma=next(a for a in attrs(mftrec) if a['typ']==0x80 and a['name']=='');assert ma['nonresident']
 assert stream(ma,0,recordBytes)==raw
 dirs=[];ordinary=[];visited=set()
 def directory(inode,path):
  assert inode not in visited;visited.add(inode)
  rootRaw=stream(ma,inode*recordBytes,recordBytes);rootRec=fix(rootRaw);aa=attrs(rootRec);exts=[]
  al=next((x for x in aa if x['typ']==0x20),None)
  if al:
   data=stream(al,0,al['size']);at=0;wanted=[]
   while at<len(data):
    typ,length,nl,no,low,ref,aid=struct.unpack_from('<IHBBQQH',data,at);assert length>=26 and length%8==0 and at+length<=len(data) and (not nl or no+2*nl<=length);name=data[at+no:at+no+2*nl].decode('utf-16le') if nl else '';ino=ref&((1<<48)-1);seq=ref>>48
    if typ in (0x90,0xa0,0xb0) and name=='$I30':
     assert low==0;source=aa
     if ino!=inode:
      raw=stream(ma,ino*recordBytes,recordBytes);fixed=fix(raw);assert struct.unpack_from('<Q',fixed,32)[0]==(inode|(struct.unpack_from('<H',rootRec,16)[0]<<48)) and struct.unpack_from('<H',fixed,16)[0]==seq;source=attrs(fixed);exts.append(dict(inode=ino,seq=seq,rawSHA=sha(raw)))
     else:assert struct.unpack_from('<H',rootRec,16)[0]==seq
     match=[x for x in source if x['typ']==typ and x['name']==name and x['aid']==aid];assert len(match)==1;wanted.append(match[0])
    at+=length
   aa=[x for x in aa if x['typ'] not in (0x90,0xa0,0xb0)]+wanted
  ri=next(x for x in aa if x['typ']==0x90 and x['name']=='$I30');rootValue=ri['value'];typ,collation,blockBytes=struct.unpack_from('<III',rootValue);assert typ==0x30 and collation==1 and blockBytes>=512 and blockBytes%512==0
  unit=cluster if cluster<=blockBytes else 512;assert rootValue[12]==blockBytes//unit
  alloc=next((x for x in aa if x['typ']==0xa0 and x['name']=='$I30'),None);bitmapAttr=next((x for x in aa if x['typ']==0xb0 and x['name']=='$I30'),None);bitmap=stream(bitmapAttr,0,bitmapAttr['size']) if bitmapAttr else b''
  entries=[];nodes=[];seen=set()
  def fixindex(raw):
   assert len(raw)==blockBytes and raw[:4]==b'INDX';a,n=struct.unpack_from('<HH',raw,4);assert n==1+blockBytes//512 and a+2*n<=len(raw);z=bytearray(raw)
   for i in range(1,n):end=i*512-2;assert raw[end:end+2]==raw[a:a+2];z[end:end+2]=raw[a+2*i:a+2*i+2]
   return bytes(z)
  def walk(node,base,depth):
   start,used,capacity=struct.unpack_from('<III',node,base);internal=node[base+12];assert internal in (0,1) and 16<=start<used<=capacity<=len(node)-base;at=base+start;end=base+used;ended=False
   while at+16<=end:
    ref,sz,ks,flags=struct.unpack_from('<QHHH',node,at);assert sz>=16 and sz%8==0 and at+sz<=end and not flags&~3 and ks<=sz-16-(8 if flags&1 else 0)
    if flags&1:
     assert internal==1 and alloc is not None and bitmapAttr is not None;vcn=struct.unpack_from('<Q',node,at+sz-8)[0];off=vcn*unit;assert off%blockBytes==0 and off+blockBytes<=alloc['size'];ix=off//blockBytes;assert ix//8<len(bitmap) and bitmap[ix//8]&(1<<(ix%8)) and ix not in seen;seen.add(ix);raw=stream(alloc,off,blockBytes);fixed=fixindex(raw);assert struct.unpack_from('<Q',fixed,16)[0]==vcn;nodes.append(dict(vcn=vcn,logicalOffset=off,depth=depth+1,rawSHA=sha(raw),fixedSHA=sha(fixed)));walk(fixed,24,depth+1)
    elif internal:assert not internal
    if flags&2:
     assert ks==0;ended=True;assert at+sz==end;break
    key=node[at+16:at+16+ks];assert ks>=66 and 66+2*key[64]<=ks;parent=struct.unpack_from('<Q',key)[0];name=key[66:66+2*key[64]].decode('utf-16le');assert parent&((1<<48)-1)==inode;entries.append(dict(inode=ref&((1<<48)-1),seq=ref>>48,name=name,namespace=key[65],parent=parent,attributes=struct.unpack_from('<I',key,56)[0]));at+=sz
   assert ended
  walk(rootValue,16,0);active={i for i in range(len(bitmap)*8) if bitmap[i//8]&(1<<(i%8))};assert active==seen
  dirs.append(dict(inode=inode,path=path,rootRecordSHA=sha(rootRaw),nodes=nodes,entries=entries))
  for e in entries:
   if e['inode']<16 or e['namespace']==2 or e['name'] in ('.','..'):continue
   child=e['inode'];name=e['name'];childPath=path.rstrip('/')+'/'+name;raw=stream(ma,child*recordBytes,recordBytes);fixed=fix(raw);assert struct.unpack_from('<H',fixed,16)[0]==e['seq'];flags=struct.unpack_from('<H',fixed,22)[0];assert flags&1
   childAttrs=attrs(fixed);isdir=bool(flags&2);reparse=any(x['typ']==0xc0 for x in childAttrs) or bool(e['attributes']&0x404);row=dict(inode=child,seq=e['seq'],parent=inode,path=childPath,directory=isdir,reparse=reparse,recordSHA=sha(raw))
   if not isdir and not reparse:
    a=next(x for x in childAttrs if x['typ']==0x80 and x['name']=='');z=stream(a,0,a['size']);row.update(bytes=len(z),sha=sha(z))
   ordinary.append(row)
   if isdir and not reparse:directory(child,childPath)
 directory(5,'/')
 expected={x['path']:x for x in q['entries']};assert set(expected)==set(x['path'] for x in ordinary)
 for x in ordinary:
  e=expected[x['path']];assert x['inode']==e['inode'] and x['directory']==e['directory']
  if e.get('status')=='exact':assert x['bytes']==e['bytes'] and x['sha']==e['sha']
  if e.get('status')=='opaque-special-held':assert x['reparse']
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],dirs=dirs,entries=ordinary))
print(json.dumps(dict(rows=rows,files=len(rows),dirs=sum(len(r['dirs']) for r in rows),entries=sum(len(r['entries']) for r in rows)),separators=(',',':')))
