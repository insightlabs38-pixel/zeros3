"""Actual checkpoint physical reuse across versions, updates and block geometries."""
import pathlib,sys,json,struct,hashlib,zlib,collections
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4717/out/source.json'))['rows'];sha=lambda b:hashlib.sha256(b).hexdigest();rows=[];all={x['profile']:x for x in src}
def data(x):
 b=(root/x['file']).read_bytes();assert sha(b)==x['sourceSHA'];return b
def units(b,bs):return [b[i*4096:(i+1)*4096] for i in range(3)]+[b[i:i+bs] for i in range(12288,len(b),bs)]
pairs=[(src[0],src[1]),(src[2],src[3]),(src[4],src[5]),(src[0],src[2]),(src[1],src[3]),(src[2],src[4]),(src[3],src[5])]
for a,b in pairs:
 z1,z2=data(a),data(b);bs1,bs2=a['blockSize'],b['blockSize'];u1,u2=units(z1,bs1),units(z2,bs2);pool={sha(x):x for x in u1};new={sha(x):x for x in u2 if sha(x) not in pool};order=b''.join(bytes.fromhex(sha(x))+struct.pack('<I',len(x)) for x in u2);records=b''.join(bytes.fromhex(h)+struct.pack('<I',len(x))+x for h,x in sorted(new.items()));wire=zlib.compress(order,9)+zlib.compress(records,9);d=zlib.decompressobj();o=d.decompress(wire);assert d.eof;r=zlib.decompress(d.unused_data);i=0;delta={}
 while i<len(r):
  h=r[i:i+32].hex();n=struct.unpack_from('<I',r,i+32)[0];i+=36;x=r[i:i+n];i+=n;assert len(x)==n and sha(x)==h;delta[h]=x
 out=bytearray()
 for j in range(0,len(o),36):
  h=o[j:j+32].hex();n=struct.unpack_from('<I',o,j+32)[0];x=(pool|delta)[h];assert len(x)==n;out.extend(x)
 assert bytes(out)==z2
 # Generic source-bound XOR control and exact 4KiB fixed-page diff, valid
 # even when database allocation sizes differ.
 padded=z1[:len(z2)]+bytes(max(0,len(z2)-len(z1)));xor=bytes(x^y for x,y in zip(padded,z2));xwire=zlib.compress(bytes.fromhex(sha(z1))+bytes.fromhex(sha(z2))+struct.pack('<Q',len(z2))+xor,9);xr=zlib.decompress(xwire);assert bytes(x^y for x,y in zip(padded,xr[72:]))==z2
 fixed=bytearray(b'DUCKP1'+bytes.fromhex(sha(z1))+bytes.fromhex(sha(z2))+struct.pack('<Q',len(z2)));ed=[]
 for j in range(0,len(z2),4096):
  x=z2[j:j+4096]
  if x!=padded[j:j+4096]:ed.append((j//4096,x))
 fixed+=struct.pack('<I',len(ed))+b''.join(struct.pack('<I',i)+x for i,x in ed);fwire=zlib.compress(fixed,9);f=zlib.decompress(fwire);size,count=struct.unpack_from('<QI',f,70);assert size==len(z2) and len(f)==82+4100*count;dest=bytearray(padded)
 for i in range(count):
  at=82+4100*i;idx=struct.unpack_from('<I',f,at)[0];dest[idx*4096:(idx+1)*4096]=f[at+4:at+4100]
 assert bytes(dest)==z2
 sameLogical=a['checks']==b['checks'];rows.append(dict(base=a['profile'],target=b['profile'],sameLogical=sameLogical,sourceBytes=len(z2),targetBlocks=len(u2),reusedBlocks=sum(sha(x) in pool for x in u2),reusedBytes=sum(len(x) for x in u2 if sha(x) in pool),newUniqueBytes=sum(map(len,new.values())),blockRecipeBytes=len(wire),fullZlibBytes=len(zlib.compress(z2,9)),xorBytes=len(xwire),fixedPosition4KBytes=len(fwire),changed4KPages=len(ed),sourceSHA=sha(z2)))
print(json.dumps(dict(rows=rows),separators=(',',':')))
