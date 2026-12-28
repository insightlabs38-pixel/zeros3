import pathlib,sys,json,struct,hashlib,gzip,zstandard,base64,io
root=pathlib.Path(sys.argv[1]);exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0]);out=[]
for codec in ['gzip','zstd']:
 p=root/f'{codec}-v1.0.parquet';b=p.read_bytes();foot=struct.unpack('<I',b[-8:-4])[0];r=Compact(b[-8-foot:-8]);m=r.val(12);md=m[4][0][1][0][3];start=md[9];q=Compact(b[start:]);h=q.val(12);payload=b[start+q.i:start+q.i+h[3]]
 if codec=='gzip':raw=gzip.decompress(payload);split=len(raw)//3;multi=gzip.compress(raw[:split],mtime=0)+gzip.compress(raw[split:],mtime=0);assert gzip.decompress(multi)==raw
 else:
  raw=zstandard.ZstdDecompressor().decompress(payload);split=len(raw)//3;zc=zstandard.ZstdCompressor(level=3);multi=zc.compress(raw[:split])+zc.compress(raw[split:]);assert zstandard.ZstdDecompressor().stream_reader(io.BytesIO(multi),read_across_frames=True).read()==raw
 assert len(raw)==h[2];out.append(dict(codec=codec,source_sha=sha(b),decoded_sha=sha(raw),decoded_bytes=len(raw),payload_sha=sha(multi),payload_b64=base64.b64encode(multi).decode(),members=2))
print(json.dumps(out,indent=2))
