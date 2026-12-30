import json,pathlib,struct,hashlib,functools,operator,sys
sha=lambda b:hashlib.sha256(b).hexdigest();MASK=(1<<64)-1
def chk(p):assert len(p)%8==0;return functools.reduce(operator.xor,((x[0]*0xbf58476d1ce4e5b9)&MASK for x in struct.iter_unpack('<Q',p)),5381)
def readmeta(z,ptr,offset):
 hs=[z[i*4096:(i+1)*4096] for i in range(3)];assert all(struct.unpack_from('<Q',h)[0]==chk(h[8:]) for h in hs);a=max([struct.unpack_from('<7Q',h,8) for h in hs[1:]],key=lambda a:a[0]);bs=a[4];slot=((bs-8)//64)//8*8;seen=set();data=bytearray();first=True
 while ptr!=MASK:
  bid=ptr&((1<<56)-1);idx=ptr>>56;assert bid<a[3] and idx<64 and ptr not in seen;seen.add(ptr);b=z[12288+bid*bs:12288+(bid+1)*bs];assert len(b)==bs and struct.unpack_from('<Q',b)[0]==chk(b[8:]);p=b[8+idx*slot:8+(idx+1)*slot];ptr=struct.unpack_from('<Q',p)[0];off=offset if first else 8;assert 8<=off<slot;data+=p[off:];first=False
 return bytes(data)
if __name__=='__main__':
 rows=json.load(open('studies/4738/out/reference.json'))['rows'];root=pathlib.Path(sys.argv[1]); out=[]
 for r in rows:
  z=(root/r['profile']).read_bytes();assert sha(z)==r['sourceSHA'];
  for x in r['entries']:
   if x['kind']==1:
    p=x['tablePointer'];b=readmeta(z,p['pointer'],p['offset']);out.append(dict(profile=r['profile'],table=x['name'],pointer=p,prefix=b[:180].hex(),streamBytes=len(b)))
 print(json.dumps(out,separators=(',',':')))
