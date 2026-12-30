"""Compare actual ordinary source snapshot reuse with logical delta lane, exact reconstruction."""
import sys,pathlib,hashlib,struct,json,lmdb,zlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();old=None;rows=[]
for label in ('base','pinned','released','compact'):
 p=root/label;z=(p/'data.mdb').read_bytes();e=lmdb.open(str(p),readonly=True,lock=False,max_dbs=4);d=e.open_db(b'objects',create=False)
 with e.begin(db=d) as t:data=dict(t.cursor())
 e.close();pages=[z[i:i+4096] for i in range(0,len(z),4096)];pageids=[sha(p) for p in pages]
 if old:
  prev,prevpages,prevdata=old;pool={sha(p):p for p in prevpages};new={sha(p):p for p in pages if sha(p) not in pool};order=b''.join(bytes.fromhex(j) for j in pageids);delta=zlib.compress(order,9)+zlib.compress(b''.join(bytes.fromhex(k)+v for k,v in sorted(new.items())),9)
  dec=zlib.decompressobj();ordered=dec.decompress(delta);assert dec.eof;records=zlib.decompress(dec.unused_data);assert len(ordered)%32==0 and len(records)%4128==0
  decoded={}
  for i in range(0,len(records),4128):
   h=records[i:i+32].hex();v=records[i+32:i+4128];assert sha(v)==h;decoded[h]=v
  rebuilt=b''.join((pool|decoded)[ordered[i:i+32].hex()] for i in range(0,len(ordered),32));assert rebuilt==z and sha(rebuilt)==sha(z)
  # Same-position page edits, bound to exact original and target source hashes.
  edit=b'LMDBP1'+bytes.fromhex(sha(prev))+bytes.fromhex(sha(z))+struct.pack('<Q',len(z));changed=[]
  for i,b in enumerate(pages):
   if i>=len(prevpages) or prevpages[i]!=b:changed.append((i,b))
  edit+=struct.pack('<I',len(changed))+b''.join(struct.pack('<I',i)+b for i,b in changed);sealed=zlib.compress(edit,9)
  r=zlib.decompress(sealed);assert r[:6]==b'LMDBP1' and r[6:38].hex()==sha(prev) and r[38:70].hex()==sha(z);size,count=struct.unpack_from('<QI',r,70);assert len(r)==82+4100*count
  target=bytearray(prev[:size]);target.extend(bytes(size-len(target)));last=-1
  for j in range(count):
   i=struct.unpack_from('<I',r,82+4100*j)[0];assert i>last and (i+1)*4096<=size;target[i*4096:(i+1)*4096]=r[86+4100*j:82+4100*(j+1)];last=i
  assert bytes(target)==z and sha(target)==r[38:70].hex()
  # Generic same-offset XOR bytes with exact source-bound replay.
  padded=prev[:len(z)]+bytes(max(0,len(z)-len(prev)));xor=bytes(a^b for a,b in zip(padded,z));xwire=zlib.compress(bytes.fromhex(sha(prev))+bytes.fromhex(sha(z))+struct.pack('<Q',len(z))+xor,9);xr=zlib.decompress(xwire);assert xr[:32].hex()==sha(prev) and xr[32:64].hex()==sha(z) and struct.unpack_from('<Q',xr,64)[0]==len(z);assert bytes(a^b for a,b in zip(padded,xr[72:]))==z
  full=zlib.compress(z,9);assert b''.join((pool|new)[h] for h in pageids)==z
  adds=sorted(set(data)-set(prevdata));removes=sorted(set(prevdata)-set(data));updates=sorted(k for k in data.keys()&prevdata.keys() if data[k]!=prevdata[k]);chg=bytearray();v=dict(prevdata)
  for k in removes:chg.extend(b'D'+struct.pack('<I',len(k))+k);del v[k]
  for k in adds+updates:chg.extend(b'P'+struct.pack('<II',len(k),len(data[k]))+k+data[k]);v[k]=data[k]
  assert v==data
  raw=zlib.decompress(zlib.compress(chg,9));v=dict(prevdata);pos=0
  while pos<len(raw):
   op=raw[pos:pos+1];pos+=1;ks=struct.unpack_from('<I',raw,pos)[0];pos+=4
   if op==b'D':key=bytes(raw[pos:pos+ks]);pos+=ks;del v[key]
   else:
    assert op==b'P';vs=struct.unpack_from('<I',raw,pos)[0];pos+=4;key=bytes(raw[pos:pos+ks]);pos+=ks;v[key]=bytes(raw[pos:pos+vs]);pos+=vs
  assert pos==len(raw) and v==data
  rows.append(dict(label=label,sourceBytes=len(z),fullZlibBytes=len(full),physicalPages=len(pages),unchangedSameOffset=sum(a==b for a,b in zip(prevpages,pages)),reusedAnyOffset=sum(h in pool for h in pageids),newUniquePages=len(new),pageRecipeBytes=len(delta),logicalAdds=len(adds),logicalDeletes=len(removes),logicalUpdates=len(updates),logicalDeltaBytes=len(chg),logicalDeltaZlibBytes=len(zlib.compress(chg,9)),sha=sha(z),metadataRecipeBytes=len(zlib.compress(order,9)),samePositionPageBytes=len(sealed),genericXorBytes=len(xwire)))
 old=z,pages,data
print(json.dumps(dict(rows=rows),separators=(',',':')))
