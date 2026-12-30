"""Independent raw PNG scanline/code proof for actual GRIB2 source-equivalent producers."""
import pathlib,sys,json,hashlib,struct,zlib,collections,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
def signmag(b):
 n=u(b);s=1<<(8*len(b)-1);return -(n&(s-1)) if n&s else n
def paeth(a,b,c):
 p=a+b-c;pa,pb,pc=abs(p-a),abs(p-b),abs(p-c);return a if pa<=pb and pa<=pc else b if pb<=pc else c
def filterval(k,a,b,c):return (0,a,b,(a+b)//2,paeth(a,b,c))[k]
def chunks(z):
 assert z[:8]==b'\x89PNG\r\n\x1a\n';at=8;rows=[]
 while at<len(z):
  n=u(z[at:at+4]);kind=z[at+4:at+8];assert at+n+12<=len(z);data=z[at+8:at+8+n];crc=u(z[at+8+n:at+12+n]);assert zlib.crc32(kind+data)==crc
  rows.append((kind,data,at));at+=12+n
  if kind==b'IEND':assert not data and at==len(z);break
 assert rows[0][0]==b'IHDR' and rows[-1][0]==b'IEND';return rows
def makechunk(kind,data):return struct.pack('>I',len(data))+kind+data+struct.pack('>I',zlib.crc32(kind+data))
def unpack_png(z,count,width):
 c=chunks(z);head=c[0][1];w,h,depth,color,comp,filt,inter=struct.unpack('>IIBBBBB',head);assert w*h==count and comp==0 and filt==0 and inter==0
 channels={0:1,2:3,6:4}[color];assert (color==0 and depth in (1,2,4,8,16)) or color in (2,6) and depth==8
 rowbytes=(w*channels*depth+7)//8;bpp=max(1,(channels*depth+7)//8);idat=b''.join(a for k,a,off in c if k==b'IDAT')
 d=zlib.decompressobj();filtered=d.decompress(idat)+d.flush();assert d.eof and not d.unused_data and len(filtered)==h*(rowbytes+1)
 prev=bytes(rowbytes);raw=bytearray();filters=[]
 for r in range(h):
  block=filtered[r*(rowbytes+1):(r+1)*(rowbytes+1)];k=block[0];assert k<=4;filters.append(k);row=bytearray(rowbytes)
  for j,x in enumerate(block[1:]):a=row[j-bpp] if j>=bpp else 0;b=prev[j];c0=prev[j-bpp] if j>=bpp else 0;row[j]=(x+filterval(k,a,b,c0))&255
  raw+=row;prev=row
 if color==0 and depth<8:
  values=[]
  for y in range(h):
   bits=np.unpackbits(np.frombuffer(raw[y*rowbytes:(y+1)*rowbytes],dtype=np.uint8));assert not np.any(bits[w*depth:]);values.extend(bits[:w*depth].reshape(w,depth).astype(np.uint64)@(np.uint64(1)<<np.arange(depth-1,-1,-1,dtype=np.uint64)))
  x=np.asarray(values,dtype=np.uint32)
 else:
  size=channels*depth//8;x=np.asarray([u(raw[i:i+size]) for i in range(0,len(raw),size)],dtype=np.uint32)
 assert len(x)==count and np.all(x<1<<width)
 # Invert filters exactly from recovered raw row bytes and recorded filter choice.
 out=bytearray();prev=bytes(rowbytes)
 for y,k in enumerate(filters):
  row=raw[y*rowbytes:(y+1)*rowbytes];out.append(k)
  for j,x0 in enumerate(row):a=row[j-bpp] if j>=bpp else 0;b=prev[j];cc=prev[j-bpp] if j>=bpp else 0;out.append((x0-filterval(k,a,b,cc))&255)
  prev=row
 assert bytes(out)==filtered
 matches=[]
 for level in range(1,10):
  for strategy in (zlib.Z_DEFAULT_STRATEGY,zlib.Z_FILTERED,zlib.Z_HUFFMAN_ONLY,zlib.Z_RLE,zlib.Z_FIXED):
   obj=zlib.compressobj(level,zlib.DEFLATED,15,8,strategy);new=obj.compress(filtered)+obj.flush()
   if new==idat:matches.append([level,strategy])
 return x,c,dict(imageWidth=w,imageHeight=h,depth=depth,color=color,rowBytes=rowbytes,filters=filters,filteredSHA=sha(filtered),filteredBytes=len(filtered),idatBytes=len(idat),idatSHA=sha(idat),idatSizes=[len(a) for k,a,off in c if k==b'IDAT'],zlibMatches=matches,rawSHA=sha(bytes(raw)))
rows=[]
for q in json.load(open('studies/4407/out/result.json')):
 if q['status']!='exact' or q['packingType']!='grid_png':continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];m=messages(b)[0][0];f=m['fields'][0];ss={a['offset']:b[a['offset']:a['offset']+a['length']] for a in m['sections']};rep=ss[f['representation']];wire=ss[f['data']][5:];assert len(rep)==21 and f['packing']==41
 ref=struct.unpack('>f',rep[11:15])[0];E=signmag(rep[15:17]);D=signmag(rep[17:19]);width=rep[19];count=f['values'];x,ch,witness=unpack_png(wire,count,width)
 v=(np.ldexp(x.astype(np.float64),E)+ref)*10.0**(-D);g=e.codes_new_from_message(b)
 try:ext=e.codes_get_array(g,'values');assert f['bitmapType']==255 and sha(v.astype('>f8').tobytes())==q['valueSHA']==sha(np.asarray(ext,dtype='>f8').tobytes())
 finally:e.codes_release(g)
 rows.append(dict(file=q['file'],sourceSHA=q['wireSHA'],wireOffset=f['data']+5,wireBytes=len(wire),wireSHA=sha(wire),width=width,count=count,ref=ref,binary=E,decimal=D,codeSHA=sha(x.astype('>u4').tobytes()),valueSHA=sha(v.astype('>f8').tobytes()),**witness));print(q['file'],witness['zlibMatches'],file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'points':sum(r['count'] for r in rows),'wireBytes':sum(r['wireBytes'] for r in rows),'exactExternalZlib':sum(bool(r['zlibMatches']) for r in rows)},separators=(',',':')))
