"""Exact GPT partition extraction from independently decoded original Apple images."""
import pathlib,sys,struct,zlib,hashlib,json,uuid
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda z:hashlib.sha256(z).hexdigest();meta=json.load(open('studies/4588/out/result.json'))['rows'];rows=[]
for q in meta:
 b=(root/(q['file']+'.raw')).read_bytes();assert sha(b)==q['virtualSHA'] and len(b)==q['virtualBytes'] and b[510:512]==b'\x55\xaa'
 def header(at):
  z=b[at*512:(at+1)*512];assert z[:8]==b'EFI PART';rev,size,crc=struct.unpack_from('<III',z,8);assert rev==0x10000 and 92<=size<=512 and zlib.crc32(z[:16]+b'\0'*4+z[20:size])==crc
  cur,other,first,last=struct.unpack_from('<QQQQ',z,24);tab,n,rs,c=struct.unpack_from('<QIII',z,72);assert cur==at and rs>=128 and n>0 and tab*512+n*rs<=len(b)
  raw=b[tab*512:tab*512+n*rs];assert zlib.crc32(raw)==c;return dict(at=at,other=other,first=first,last=last,table=tab,entries=n,entryBytes=rs,headerSHA=sha(z[:size]),tableSHA=sha(raw)),raw
 p,a=header(1);back,z=header(p['other']);assert back['other']==1 and a==z and p['first']==back['first'] and p['last']==back['last'];entries=[]
 for i in range(p['entries']):
  r=a[i*p['entryBytes']:(i+1)*p['entryBytes']]
  if not any(r[:16]):continue
  tp=str(uuid.UUID(bytes_le=r[:16]));lo,hi,flags=struct.unpack_from('<QQQ',r,32);assert p['first']<=lo<=hi<=p['last'];name=r[56:128].decode('utf-16le').rstrip('\0');x=b[lo*512:(hi+1)*512];entries.append(dict(index=i,type=tp,start=lo,end=hi,name=name,sha=sha(x),bytes=len(x)))
  if tp=='48465300-0000-11aa-aa11-00306543ecac':
   assert x[1024:1028]==b'H+\0\4';folder=out/q['file'];folder.mkdir(exist_ok=True);(folder/'hfsplus.raw').write_bytes(x)
 rows.append(dict(file=q['file'],virtualSHA=q['virtualSHA'],primary=p,backup=back,entries=entries))
print(json.dumps(dict(rows=rows),separators=(',',':')))
