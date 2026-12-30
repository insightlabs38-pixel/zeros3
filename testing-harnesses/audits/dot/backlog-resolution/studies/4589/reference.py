"""Independent original UDIF and sparseimage map and decoded virtual bytes."""
import pathlib,sys,json,hashlib,struct,zlib,plistlib
root=pathlib.Path(sys.argv[1]);oracle=pathlib.Path(sys.argv[2]);sha=lambda b:hashlib.sha256(b).hexdigest();q={x['file']:x for x in json.load(open('studies/4588/out/result.json'))['rows']};rows=[]
p=root/'hfsplus_zlib.dmg';b=p.read_bytes();assert sha(b)==q[p.name]['sourceSHA'];f=b[-512:];assert f[:4]==b'koly' and struct.unpack_from('>II',f,4)==(4,512);flags=struct.unpack_from('>I',f,12)[0];dataOff,dataBytes,resourceOff,resourceBytes=struct.unpack_from('>QQQQ',f,24);segment,segments=struct.unpack_from('>II',f,56);xmlOff,xmlBytes=struct.unpack_from('>QQ',f,216);sectors=struct.unpack_from('>Q',f,492)[0];assert flags==1 and dataOff==0 and dataBytes==xmlOff and resourceOff==resourceBytes==0 and segment in (0,1) and segments in (0,1) and xmlOff+xmlBytes==len(b)-512;assert struct.unpack_from('>II',f,80)==(0,0)
doc=plistlib.loads(b[xmlOff:xmlOff+xmlBytes]);out=bytearray(sectors*512);parts=[];stored=[];atSector=0;master=[]
for x in doc['resource-fork']['blkx']:
 z=x['Data'];assert z[:4]==b'mish' and struct.unpack_from('>I',z,4)[0]==1;start,count,dataOffset=struct.unpack_from('>QQQ',z,8);nr=struct.unpack_from('>I',z,200)[0];assert len(z)==204+nr*40 and start==atSector and dataOffset==0 and start+count<=sectors
 crcType,crcSize,declared=struct.unpack_from('>III',z,64);assert (crcType,crcSize)==(2,32);master.append(z[72:76]);part=bytearray(count*512);runs=[];logical=0
 for i in range(nr):
  typ,comment,lo,n,off,k=struct.unpack_from('>IIQQQQ',z,204+40*i);assert lo==logical
  if typ==0xffffffff:assert i==nr-1 and n==off==k==0 and lo==count;break
  assert n>0 and lo+n<=count and off<=dataBytes and k<=dataBytes-off;raw=b[off:off+k]
  if typ in (0,2):assert k==0;decoded=b'\0'*(n*512)
  elif typ==0x80000005:
   reader=zlib.decompressobj();decoded=reader.decompress(raw,n*512+1)+reader.flush();assert reader.eof and not reader.unused_data and not reader.unconsumed_tail and len(decoded)==n*512;stored.append((off,off+k))
  elif typ==1:assert k==n*512;decoded=raw;stored.append((off,off+k))
  else:raise ValueError(typ)
  part[lo*512:(lo+n)*512]=decoded;logical+=n;runs.append(dict(type=typ,comment=comment,logical=(start+lo)*512,bytes=n*512,offset=off,stored=k,storedSHA=sha(raw),logicalSHA=sha(decoded)))
 assert logical==count;out[start*512:(start+count)*512]=part;atSector+=count;actual=zlib.crc32(part);parts.append(dict(name=x['Name'],start=start,sectors=count,tableSHA=sha(z),crcDeclared=declared,crcVirtual=actual,crcStatus='exact' if actual==declared else ('declared-zero-sparse' if declared==0 and all(r['stored']==0 for r in runs) else 'mismatch'),runs=runs))
assert atSector==sectors and all(a[1]<=c[0] for a,c in zip(sorted(stored),sorted(stored)[1:]));masterCRC=zlib.crc32(b''.join(master));assert struct.unpack_from('>III',f,352)==(2,32,masterCRC)
assert bytes(out)==(oracle/(p.name+'.raw')).read_bytes() and sha(out)==q[p.name]['virtualSHA']
rows.append(dict(file=p.name,sourceSHA=sha(b),virtualSHA=sha(out),virtualBytes=len(out),footerSHA=sha(f),xmlSHA=sha(b[xmlOff:xmlOff+xmlBytes]),dataOffset=dataOff,dataBytes=dataBytes,masterCRC=masterCRC,parts=parts))
p=root/'hfsplus.sparseimage';b=p.read_bytes();assert sha(b)==q[p.name]['sourceSHA'];header=b[:4096];magic,version,bandSectors,kind,total=struct.unpack_from('>IIIII',header);assert magic==0x73707273 and version==3 and kind==1 and bandSectors>0 and total>0 and struct.unpack_from('>I',header,32)[0]==total
band=bandSectors*512;size=total*512;assert (len(b)-4096)%band==0;count=(len(b)-4096)//band;idx=struct.unpack_from('>'+'I'*count,header,64);assert len(set(idx))==count and all(1<=i<=(size+band-1)//band for i in idx);assert not any(header[64+4*count:])
out=bytearray(size);bands=[]
for j,i in enumerate(idx):
 off=4096+j*band;logical=(i-1)*band;n=min(band,size-logical);z=b[off:off+n];out[logical:logical+n]=z;bands.append(dict(index=i,logical=logical,offset=off,bytes=n,sha=sha(z)))
assert bytes(out)==(oracle/(p.name+'.raw')).read_bytes() and sha(out)==q[p.name]['virtualSHA']
rows.append(dict(file=p.name,sourceSHA=sha(b),virtualSHA=sha(out),virtualBytes=size,headerSHA=sha(header),bandBytes=band,bands=bands))
print(json.dumps(dict(rows=rows),separators=(',',':')))
