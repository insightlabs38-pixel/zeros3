import pathlib,sys,json,hashlib,zlib,struct
root=pathlib.Path(sys.argv[1]);m=json.load(open('studies/4732/out/cuts.json'));sha=lambda b:hashlib.sha256(b).hexdigest();src=json.load(open('studies/4717/out/source.json'))['rows'];stores={};out=[]
for x in src:
 p=root/x['file'];z=p.read_bytes();assert sha(z)==x['sourceSHA'];k=next(k for k in m if pathlib.Path(k).name==p.name);rows=[];at=0
 for q in m[k]:
  assert q['Offset']==at;v=z[at:at+q['Bytes']];assert sha(v)==q['SHA'];rows.append((q['SHA'],v));at+=q['Bytes']
 assert at==len(z);stores[x['profile']]=rows
for x in json.load(open('studies/4731/out/reference.json'))['rows']:
 a,b=x['base'],x['target'];old=dict(stores[a]);target=stores[b];new={h:v for h,v in target if h not in old};manifest=b''.join(bytes.fromhex(h)+struct.pack('<I',len(v)) for h,v in target);records=b''.join(bytes.fromhex(h)+struct.pack('<I',len(v))+v for h,v in sorted(new.items()));wire=zlib.compress(manifest,9)+zlib.compress(records,9);d=zlib.decompressobj();m1=d.decompress(wire);assert d.eof;rec=zlib.decompress(d.unused_data);i=0;received={}
 while i<len(rec):
  h=rec[i:i+32].hex();n=struct.unpack_from('<I',rec,i+32)[0];i+=36;v=rec[i:i+n];i+=n;assert len(v)==n and sha(v)==h;received[h]=v
 raw=bytearray()
 for i in range(0,len(m1),36):
  h=m1[i:i+32].hex();n=struct.unpack_from('<I',m1,i+32)[0];v=(old|received)[h];assert len(v)==n;raw.extend(v)
 assert sha(raw)==x['sourceSHA']
 out.append(dict(base=a,target=b,chunks=len(target),reusedChunks=sum(h in old for h,v in target),reusedBytes=sum(len(v) for h,v in target if h in old),nativeBoundaryRecipeBytes=len(wire),physicalRecipeBytes=x['blockRecipeBytes'],fixedPosition4KBytes=x['fixedPosition4KBytes'],fullZlibBytes=x['fullZlibBytes'],sameLogical=x['sameLogical']))
print(json.dumps(dict(rows=out),separators=(',',':')))
