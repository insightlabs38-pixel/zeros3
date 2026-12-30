import sys,pathlib,json,hashlib,zlib,struct
root=pathlib.Path(sys.argv[1]);m=json.load(open('studies/4701/out/native-cuts.json'));sha=lambda b:hashlib.sha256(b).hexdigest();rows=[];old=None
for n in ('base','pinned','released','compact'):
 p=root/n/'data.mdb';z=p.read_bytes();c=m[str(p)];blocks=[]
 for i,r in enumerate(c):
  assert r['Offset']==sum(len(b) for h,b in blocks);b=z[r['Offset']:r['Offset']+r['Bytes']];assert sha(b)==r['SHA'];blocks.append((r['SHA'],b))
 assert b''.join(b for h,b in blocks)==z
 if old:
  pool=dict(old);new={h:b for h,b in blocks if h not in pool};manifest=b''.join(bytes.fromhex(h)+struct.pack('<I',len(b)) for h,b in blocks);records=b''.join(bytes.fromhex(h)+struct.pack('<I',len(b))+b for h,b in sorted(new.items()));wire=zlib.compress(manifest,9)+zlib.compress(records,9);d=zlib.decompressobj();mbytes=d.decompress(wire);assert d.eof;rec=zlib.decompress(d.unused_data);i=0;received={}
  while i<len(rec):
   h=rec[i:i+32].hex();k=struct.unpack_from('<I',rec,i+32)[0];i+=36;b=rec[i:i+k];i+=k;assert len(b)==k and sha(b)==h;received[h]=b
  out=bytearray()
  for i in range(0,len(mbytes),36):
   h=mbytes[i:i+32].hex();nbytes=struct.unpack_from('<I',mbytes,i+32)[0];b=(pool|received)[h];assert len(b)==nbytes;out.extend(b)
  assert bytes(out)==z
  rows.append(dict(label=n,sourceBytes=len(z),chunks=len(blocks),reusedChunks=sum(h in pool for h,b in blocks),reusedBytes=sum(len(b) for h,b in blocks if h in pool),missUniqueBytes=sum(map(len,new.values())),serializedCDCRecipeBytes=len(wire),fullZlibBytes=len(zlib.compress(z,9))))
 old=blocks
print(json.dumps(dict(rows=rows),separators=(',',':')))
