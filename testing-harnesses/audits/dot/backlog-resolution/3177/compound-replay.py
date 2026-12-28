import fractions,pathlib,sys,struct,hashlib,json,pyarrow.parquet as pq,numpy as np,zstandard
root=pathlib.Path(sys.argv[1]);f=pq.ParquetFile(root/'alp_extended.zstd.parquet');xs=json.load(open('studies/3159/out/result.json'));src=(root/'alp_extended.zstd.parquet').read_bytes()
s=pathlib.Path('studies/3167/replay.py').read_text();exec(s[s.index('def U('):s.index('rows=[]')])
exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0])
foot=struct.unpack('<I',src[-8:-4])[0];r=Compact(src[-8-foot:-8]);m=r.val(12)
zc=zstandard.ZstdCompressor(level=3);zd=zstandard.ZstdDecompressor();raws={};pieces=[];opaque=[];recipes=[];rebuild=[];last=0
for x in xs:
 w=x['width'];key=(x['group'],w);md=m[4][x['group']][1][x['column']][3];start=md[9];end=start+md[7];q=Compact(src[start:end]);h=q.val(12);at=start+q.i;at+=4+struct.unpack_from('<I',src,at)[0];p=src[at:end];assert hashlib.sha256(p).hexdigest()==x['wire_sha']
 if key not in raws:
  a=f.read_row_group(x['group'],columns=['float_plain' if w==4 else 'double_plain']).column(0).combine_chunks();valid=a.is_valid().to_numpy(zero_copy_only=False);raws[key]=np.frombuffer(a.buffers()[1],dtype='<u4' if w==4 else '<u8',count=len(a))[valid].tobytes()
 raw=raws[key];recipe,c=encode(p,raw,w);assert replay(recipe,raw,w)==p;z=zc.compress(recipe);assert zd.decompress(z)==recipe
 assert at>=last;opaque.append(src[last:at]);recipes.append(z);pieces.append((key,at,end,len(recipe),len(z)));last=end
opaque.append(src[last:]);nonalp=b''.join(opaque)
# Serialize exact lengths and source binding with a compact explicit manifest;
# use independently compressed opaque span stream, recipes, and unique values.
desc=bytearray(b'ALPR1');desc+=hashlib.sha256(src).digest()+U(len(src))+U(len(pieces))
for j,(key,at,end,n,z) in enumerate(pieces):
 desc+=U(len(opaque[j]))+U(key[0])+U(key[1])+U(end-at)+U(n)+U(z)
desc+=U(len(opaque[-1]));zopaque=zc.compress(nonalp);zdesc=zc.compress(bytes(desc));zraws={}
for key,raw in raws.items():
 w=key[1];bss=np.frombuffer(raw,dtype='u1').reshape(-1,w).T.copy().tobytes();candidates=[(0,zc.compress(raw)),(1,zc.compress(bss))];mode,z=min(candidates,key=lambda x:len(x[1]));zraws[key]=(mode,z,len(raw))
# Replay using only compressed metadata, opaque bytes, unique semantic streams and recipe data.
op=zd.decompress(zopaque);rest=bytearray();pos=0
for j,(key,at,end,n,z) in enumerate(pieces):
 k=len(opaque[j]);rest+=op[pos:pos+k];pos+=k
 mode,rr,size=zraws[key];raw=zd.decompress(rr)
 if mode:raw=np.frombuffer(raw,dtype='u1').reshape(key[1],-1).T.copy().tobytes()
 assert len(raw)==size;wire=replay(zd.decompress(recipes[j]),raw,key[1]);assert len(wire)==end-at;rest+=wire
rest+=op[pos:];assert rest==src
# Data-directory headers for the unique semantic streams are explicit.
rawmeta=sum(len(U(k[0]))+len(U(k[1]))+1+len(U(v[2]))+len(U(len(v[1]))) for k,v in zraws.items())
cost=dict(source_bytes=len(src),source_zstd=len(zc.compress(src)),nonALP_bytes=len(nonalp),nonALP_zstd=len(zopaque),recipe_raw=sum(q[3] for q in pieces),recipe_zstd=sum(len(x) for x in recipes),descriptor_zstd=len(zdesc),unique_semantic_raw=sum(len(x) for x in raws.values()),unique_semantic_zstd=sum(len(z[1]) for z in zraws.values()),unique_semantic_directory=rawmeta)
cost['separate_semantic_replay_bytes']=cost['nonALP_zstd']+cost['recipe_zstd']+cost['descriptor_zstd']+cost['unique_semantic_zstd']+rawmeta
cost['shared_plain_reference_model_bytes']=cost['nonALP_zstd']+cost['recipe_zstd']+cost['descriptor_zstd']
print(json.dumps(dict(cost=cost,sha=hashlib.sha256(rest).hexdigest(),pages=len(pieces),unique_streams=len(raws),note='Exact whole file replay for separate semantic streams; shared PLAIN reference cost is model only, requires cross-column dependency and equivalent independently qualified decoder. No native pack/device/latency claim.'),indent=2))
