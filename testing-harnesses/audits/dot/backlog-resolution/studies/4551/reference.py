"""Independent NTFS selected MFT record and named stream proof from actual retained images."""
import pathlib,sys,json,hashlib,struct,gzip
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for q in json.load(open('studies/4550/out/result.json'))['rows']:
 p=root/q['file'];b=p.read_bytes();assert sha(b)==q['fileSHA'];sector=struct.unpack_from('<H',b,11)[0];cluster=sector*b[13];mft,mirror=struct.unpack_from('<QQ',b,48);rec=struct.unpack_from('b',b,64)[0];recordBytes=1<<-rec if rec<0 else rec*cluster
 assert b[3:11]==b'NTFS    ' and b[510:512]==b'\x55\xaa' and recordBytes in (1024,4096);assert b[-sector:][:84]==b[:84]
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
 records=[]
 for line in q['listing'].splitlines():
  i,nm=line.split(maxsplit=1);i=int(i);raw=stream(ma,i*recordBytes,recordBytes);rec=fix(raw);assert struct.unpack_from('<H',rec,22)[0]&1 and struct.unpack_from('<Q',rec,32)[0]==0
  aa=attrs(rec);names=[];baseSeq=struct.unpack_from('<H',rec,16)[0];al=next((x for x in aa if x['typ']==0x20),None);exts={};resolved=[]
  if al:
   blob=stream(al,0,al['size']);at=0
   while at<len(blob):
    typ,length,nl,no,low,ref,aid=struct.unpack_from('<IHBBQQH',blob,at);assert length>=26 and length%8==0 and at+length<=len(blob);name=blob[at+no:at+no+2*nl].decode('utf-16le') if nl else '';ino=ref&((1<<48)-1);seq=ref>>48
    if typ in (0x30,0x80):
     assert low==0
     if ino==i:assert seq==baseSeq;source=aa;rs=sha(raw)
     else:
      if ino not in exts:
       eraw=stream(ma,ino*recordBytes,recordBytes);fixed=fix(eraw);assert struct.unpack_from('<Q',fixed,32)[0]==(i|(baseSeq<<48)) and struct.unpack_from('<H',fixed,16)[0]==seq;exts[ino]=(seq,sha(eraw),attrs(fixed))
      eseq,rs,source=exts[ino];assert eseq==seq
     match=[a for a in source if a['typ']==typ and a['name']==name and a['aid']==aid];assert len(match)==1;resolved.append(match[0]|dict(dataInode=ino,dataRecordSHA=rs,dataSequence=seq))
    at+=length
  else:resolved=[x|dict(dataInode=i,dataRecordSHA=sha(raw),dataSequence=baseSeq) for x in aa]
  aa=resolved
  for a in aa:
   if a['typ']==0x30:
    v=a['value'];parent=struct.unpack_from('<Q',v)[0]&((1<<48)-1);n=v[64];name=v[66:66+2*n].decode('utf-16le');names.append(dict(parent=parent,name=name))
  assert dict(parent=5,name=nm) in names;streams=[]
  for want in (x for x in q['files'] if x['name']==nm):
   a=next(x for x in aa if x['typ']==0x80 and x['name']==(want['stream'] or ''));assert a['flags']==0;z=stream(a,0,a['size']);assert len(z)==want['bytes'] and sha(z)==want['sha'];streams.append({k:v for k,v in a.items() if k!='value'}|dict(sha=sha(z)))
  records.append(dict(inode=i,name=nm,recordSHA=sha(raw),fixedSHA=sha(rec),extensions=len(exts),names=names,streams=streams))
 rows.append(dict(cluster=cluster,sector=sector,recordBytes=recordBytes,mftLCN=mft,mirrorLCN=mirror,fileSHA=q['fileSHA'],mftSize=ma['size'],mftRuns=ma['runs'],records=records))
print(json.dumps(dict(rows=rows,files=len(rows),records=sum(len(r['records']) for r in rows),streams=sum(len(x['streams']) for r in rows for x in r['records']),logicalBytes=sum(s['size'] for r in rows for x in r['records'] for s in x['streams'])),separators=(',',':')))
