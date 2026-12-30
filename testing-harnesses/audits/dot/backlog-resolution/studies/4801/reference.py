import pathlib,sys,json,struct,csv,hashlib,ctypes,collections
p=pathlib.Path('studies/4798/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);scan=g['scan'];varlena=g['varlena'];sha=g['sha']
lib=ctypes.CDLL('liblz4.so.1');lib.LZ4_decompress_safe.argtypes=[ctypes.c_void_p,ctypes.c_void_p,ctypes.c_int,ctypes.c_int];lib.LZ4_decompress_safe.restype=ctypes.c_int

def pglz(p,n):
 out=bytearray();i=0
 while i<len(p) and len(out)<n:
  ctrl=p[i];i+=1
  for bit in range(8):
   if len(out)==n or i==len(p):break
   if ctrl&(1<<bit):
    assert i+2<=len(p);a,b=p[i:i+2];i+=2;length=(a&15)+3;off=((a&240)<<4)|b
    if length==18:assert i<len(p);length+=p[i];i+=1
    assert 0<off<=len(out) and length<=n-len(out)
    for _ in range(length):out.append(out[-off])
   else:out.append(p[i]);i+=1
 assert i==len(p) and len(out)==n;return bytes(out)
def decode(p,codec,n):
 if codec==0:return pglz(p,n)
 assert codec==1;b=ctypes.create_string_buffer(n);assert lib.LZ4_decompress_safe(p,b,len(p),n)==n;return b.raw
root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4800/out/source.json')):
 s=root/a['codec'];base=(s/'base.bin').read_bytes();toast=(s/'toast.bin').read_bytes();known={x['file']:x for x in a['files']};assert sha(base)==known['base.bin']['sourceSHA'] and sha(toast)==known['toast.bin']['sourceSHA'];oid=int(next(x['oid'] for x in csv.DictReader(open(s/'paths.csv')) if x['n']=='toast'));tuples={};chunks=collections.defaultdict(dict)
 for b,lp,th,q,n,off in scan(base):tuples[f'({b},{lp})']=(q,th,off)
 for b,lp,th,q,n,off in scan(toast):
  at=th['t_hoff'];vid,seq=struct.unpack_from('<Ii',q,at);raw,st=varlena(q,at+8);assert seq not in chunks[vid];chunks[vid][seq]=(raw,dict(sequence=seq,block=b,lp=lp,offset=off+st,bytes=len(raw),sha=sha(raw)))
 rows=[]
 for arow in csv.DictReader(open(s/'visible.csv')):
  q,th,off=tuples[arow['ctid']];at=th['t_hoff'];key=struct.unpack_from('<q',q,at)[0];assert key==int(arow['k']);at+=8
  if arow['octet_length']=='':assert th['t_bits'][1]=='0';rows.append(dict(key=key,ctid=arow['ctid'],mode='null'));continue
  n=int(arow['octet_length']);codec=None;ptr=None;wire=None;cs=[]
  if q[at:at+2]==bytes((1,18)):
   raw,ext,vid,rel=struct.unpack_from('<iIII',q,at+2);size=ext&0x3fffffff;method=ext>>30;assert raw==n+4 and rel==oid;seq=chunks[vid];assert sorted(seq)==list(range(len(seq)));wire=b''.join(seq[j][0] for j in range(len(seq)));cs=[seq[j][1] for j in range(len(seq))];assert len(wire)==size;ptr=dict(raw=raw,stored=size,method=method,valueID=vid,toastOID=rel)
   if size<n:
    tc=struct.unpack_from('<I',wire)[0];assert tc&0x3fffffff==n and tc>>30==method;codec=method;data=decode(wire[4:],codec,n);mode='external-compressed'
   else:assert size==n;data=wire;mode='external-plain'
   assert int(arow['stored'])==size
  elif q[at]&1:n1=q[at]>>1;data=q[at+1:at+n1];mode='inline-short';assert len(data)==n
  else:
   at=(at+3)//4*4;v=struct.unpack_from('<I',q,at)[0];size=v>>2;assert at+size==len(q)
   if v&3==2:
    wire=q[at+4:at+size];tc=struct.unpack_from('<I',wire)[0];assert tc&0x3fffffff==n;codec=tc>>30;data=decode(wire[4:],codec,n);mode='inline-compressed'
   else:assert v&3==0;data=q[at+4:at+size];mode='inline-plain'
  assert len(data)==n and hashlib.md5(data).hexdigest()==arow['md5'];assert arow['codec']==({0:'pglz',1:'lz4'}[codec] if codec is not None else '')
  ranges=[dict(offset=o,count=k,sha=sha(data[o:o+k])) for o,k in [(0,min(17,n)),(n//2,min(37,n-n//2)),(max(0,n-17),min(17,n)),(n,0)]];rows.append(dict(key=key,ctid=arow['ctid'],mode=mode,codec=codec,raw=n,sha=sha(data),wireBytes=len(wire) if wire else None,wireSHA=sha(wire) if wire else None,pointer=ptr,chunks=cs,ranges=ranges))
 out.append(dict(codec=a['codec'],baseSHA=sha(base),toastSHA=sha(toast),toastOID=oid,rows=rows))
print(json.dumps(out,separators=(',',':')))
