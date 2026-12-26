"""Actual streaming Zstd concatenated frames with oversized declared window."""
import hashlib,json,pathlib,sys,zstandard as z
src=pathlib.Path(sys.argv[1]).read_bytes();out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
params=z.ZstdCompressionParameters.from_level(3,window_log=23,force_max_window=True,write_content_size=False)
raw=bytearray();plain=bytearray();frames=[]
for i in range(8):
 # Real disjoint source slices; within a frame repeated source ranges induce
 # reproducible model-coded sequences, not synthetic constant data.
 b=src[i*262144:(i+1)*262144]*2
 c=z.ZstdCompressor(compression_params=params).compressobj()
 w=c.compress(b[:131072])+c.compress(b[131072:])+c.flush()
 p=z.get_frame_parameters(w)
 assert p.window_size==8*1024*1024
 frames.append(dict(off=len(raw),compressed=len(w),plain=len(b),window=p.window_size,sha=hashlib.sha256(w).hexdigest()))
 raw.extend(w);plain.extend(b)
import io
assert z.ZstdDecompressor().stream_reader(io.BytesIO(raw)).read()==plain
(out/"multiframe.zst").write_bytes(raw);(out/"multiframe.plain").write_bytes(plain)
print(json.dumps(dict(frames=frames,raw_sha=hashlib.sha256(raw).hexdigest(),plain_sha=hashlib.sha256(plain).hexdigest(),raw_bytes=len(raw),plain_bytes=len(plain)),indent=2))
