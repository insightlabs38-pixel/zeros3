import pathlib,sys,struct,hashlib,json,fractions,pyarrow.parquet as pq,numpy as np,zstandard
root=pathlib.Path(sys.argv[1]);src=(root/'alp_extended.zstd.parquet').read_bytes();assert hashlib.sha256(src).hexdigest()=='b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0'
xs=json.load(open('studies/3159/out/result.json'));s=pathlib.Path('studies/3167/replay.py').read_text();exec(s[s.index('def U('):s.index('rows=[]')]);exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0])
s=pathlib.Path('studies/3158/alp-golden-oracle.py').read_text();exec(s[s.index('def levels('):s.index('def alp(')])
foot=struct.unpack('<I',src[-8:-4])[0];r=Compact(src[-8-foot:-8]);m=r.val(12);zc=zstandard.ZstdCompressor(level=3);zd=zstandard.ZstdDecompressor();raws={};plain_source={};pieces=[];opaque=[];recipes=[];last=0
for gi,g in enumerate(m[4]):
 for ci in [0,1]:
  md=g[1][ci][3];p=md[9];q=Compact(src[p:p+md[7]]);h=q.val(12);assert h[1]==0 and h[5][2]==0 and md[4]==6 and p+q.i+h[3]==p+md[7]
  start=p+q.i;end=start+h[3];body=zd.decompress(src[start:end],max_output_size=h[2]);ll=struct.unpack_from('<I',body)[0];valid=levels(body[4:4+ll],h[5][1]);key=(gi,4 if ci==0 else 8);raw=body[4+ll:];assert len(raw)==sum(valid)*key[1]
  raws[key]=raw;plain_source[key]=(start,end,h[2],h[5][1],hashlib.sha256(raw).digest())
for x in xs:
 w=x['width'];key=(x['group'],w);md=m[4][x['group']][1][x['column']][3];p=md[9];end=p+md[7];q=Compact(src[p:end]);h=q.val(12);at=p+q.i;ll=struct.unpack_from('<I',src,at)[0];at+=4+ll;raw=raws[key];assert hashlib.sha256(raw).hexdigest()==x['decoded_sha']
 recipe,c=encode(src[at:end],raw,w);z=zc.compress(recipe);assert at>=last;opaque.append(src[last:at]);recipes.append(z);pieces.append((key,at,end,len(recipe),len(z)));last=end
opaque.append(src[last:]);nonalp=b''.join(opaque)
# Map known source PLAIN payload to the retained opaque stream. Entire
# payload must fall in one retained span; no guessed overlap is permitted.
def opaque_offset(a,b):
 cut=0
 for key,x,y,n,z in pieces:
  if b<=x:return a-cut
  assert a>=y
  cut+=y-x
 return a-cut
desc=bytearray(b'ALPR2');desc+=hashlib.sha256(src).digest()+U(len(src))+U(len(pieces))+U(len(plain_source))
for key,(a,b,unc,rows,sha) in sorted(plain_source.items()):
 desc+=U(key[0])+U(key[1])+U(opaque_offset(a,b))+U(b-a)+U(unc)+U(rows)+sha
for j,(key,a,b,n,z) in enumerate(pieces):desc+=U(len(opaque[j]))+U(key[0])+U(key[1])+U(b-a)+U(n)+U(z)
desc+=U(len(opaque[-1]));zdesc=zc.compress(bytes(desc));zopaque=zc.compress(nonalp)
# Independent replay accepts only serialized transport bytes. Original file,
# external Arrow arrays, source offsets and producer objects not available.
def restore(zdesc,zopaque,recipe_stream):
 d=zd.decompress(zdesc);op=zd.decompress(zopaque);assert d[:5]==b'ALPR2';want=d[5:37];p=37;size,p=get(d,p);count,p=get(d,p);nref,p=get(d,p);refs={}
 for _ in range(nref):
  gi,p=get(d,p);w,p=get(d,p);off,p=get(d,p);n,p=get(d,p);unc,p=get(d,p);rows,p=get(d,p);sha=d[p:p+32];p+=32
  b=zd.decompress(op[off:off+n],max_output_size=unc);assert len(b)==unc;ll=struct.unpack_from('<I',b)[0];valid=levels(b[4:4+ll],rows);raw=b[4+ll:];assert len(raw)==sum(valid)*w and hashlib.sha256(raw).digest()==sha;refs[(gi,w)]=raw
 out=bytearray();opos=rpos=0
 for _ in range(count):
  before,p=get(d,p);gi,p=get(d,p);w,p=get(d,p);wire,p=get(d,p);rec,p=get(d,p);z,p=get(d,p);out+=op[opos:opos+before];opos+=before
  r=zd.decompress(recipe_stream[rpos:rpos+z],max_output_size=rec);rpos+=z;assert len(r)==rec
  a=replay(r,refs[(gi,w)],w);assert len(a)==wire;out+=a
 tail,p=get(d,p);out+=op[opos:opos+tail];assert p==len(d) and opos+tail==len(op) and rpos==len(recipe_stream) and len(out)==size and hashlib.sha256(out).digest()==want
 return bytes(out)
r=restore(zdesc,zopaque,b''.join(recipes));assert r==src
cost=dict(source_bytes=len(src),source_zstd=len(zc.compress(src)),opaque_zstd=len(zopaque),descriptor_zstd=len(zdesc),recipes_zstd=sum(len(x) for x in recipes),shared_replay_bytes=len(zopaque)+len(zdesc)+sum(len(x) for x in recipes))
print(json.dumps(dict(cost=cost,sha=hashlib.sha256(r).hexdigest(),pages=len(pieces),plain_sources=len(plain_source),exact_full_replay=True,note='Single actual golden fixture with intentionally duplicated semantic streams. Exact serialized replay, not native pack bytes or general storage guarantee.'),indent=2))
