import pathlib,sys,json,struct,csv,hashlib,collections,math
p=pathlib.Path('studies/4793/reference.py').read_text();g={};exec(p[:p.index('\nroot=')],g);header=g['header'];items=g['items'];tuplehead=g['tuplehead'];root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4869/out/source.json'))
for f in m['files']:assert sha((root/f['file']).read_bytes())==f['sourceSHA']
counts=collections.Counter()
def array(p):
 ndim,off,oid=struct.unpack_from('<iiI',p);assert 0<=ndim<=6 and oid in (23,701,25);at=12+8*ndim;dims=struct.unpack_from('<'+'i'*ndim,p,12);lower=struct.unpack_from('<'+'i'*ndim,p,12+4*ndim);assert all(n>0 for n in dims);n=math.prod(dims) if ndim else 0;bitmap=p[at:at+(n+7)//8] if off else None;data=((at+4+((n+7)//8 if off else 0)+7)&~7)-4;assert not off or off==data+4;at=data
 out=bytearray(struct.pack('>iiI',ndim,bool(off),oid));counts['arrays']+=1;counts['elements']+=n;counts['dimensions']+=ndim;counts['type'+str(oid)]+=1
 if not n:counts['empty']+=1
 for x,y in zip(dims,lower):out+=struct.pack('>ii',x,y)
 for i in range(n):
  if bitmap is not None and not(bitmap[i//8]&(1<<(i%8))):out+=struct.pack('>i',-1);counts['nullElements']+=1;continue
  align=8 if oid==701 else 4;at=((at+4+align-1)&~(align-1))-4
  if oid==23:v=p[at:at+4][::-1];at+=4
  elif oid==701:v=p[at:at+8][::-1];at+=8
  else:
   if p[at]&1:z=p[at]>>1;assert z>=1;v=p[at+1:at+z];at+=z
   else:z=struct.unpack_from('<I',p,at)[0];assert z&3==0;z>>=2;v=p[at+4:at+z];at+=z
  out+=struct.pack('>i',len(v))+v
 assert at<=len(p) and len(p)-at<8 and not any(p[at:]),(oid,at,len(p));return out.hex()
p=(root/'heap.bin').read_bytes();data={};payloads={}
for b in range(len(p)//8192):
 page=p[b*8192:(b+1)*8192];h=header(page,b)
 if not h:continue
 for x in items(page,h):
  if x['lp_flags']!=1:continue
  th,q,n=tuplehead(page,x['lp_off'],x['lp_len']);assert n==4;at=th['t_hoff'];v=[q[at:at+4][::-1].hex()];at+=4;payload=[]
  for j in range(1,4):
   if th['t_bits'] and th['t_bits'][j]=='0':v.append('-');payload.append(None);counts['nullArrays']+=1;continue
   if q[at]&1:z=q[at]>>1;raw=q[at+1:at+z];at+=z
   else:align=8 if j==2 else 4;at=(at+align-1)//align*align;z=struct.unpack_from('<I',q,at)[0];assert z&3==0;z>>=2;raw=q[at+4:at+z];at+=z
   v.append(array(raw));payload.append(dict(bytes=len(raw),sha=sha(raw)))
  assert at==len(q);data[f"({b},{x['lp']})"]=v;payloads[f"({b},{x['lp']})"]=payload
rows=list(csv.reader(open(root/'oracle.csv')))[1:];hash=hashlib.sha256()
for r in rows:
 assert data[r[0]]==r[1:],(r,data[r[0]])
 for v in r[2:]:
  if v=='-':hash.update(b'\0')
  else:b=bytes.fromhex(v);hash.update(b'\1'+struct.pack('<I',len(b))+b)
print(json.dumps(dict(sourceSHA=sha(p),sourceBytes=len(p),rows=len(rows),counts=dict(counts),digest=hash.hexdigest(),payloads=payloads),separators=(',',':')))
