"""Create real large Snappy pages and independently encoded raw blocks."""
import ctypes as C, pathlib,sys,struct,hashlib
import numpy as np,pyarrow as pa,pyarrow.parquet as pq
src,p=map(pathlib.Path,sys.argv[1:]);p.mkdir(exist_ok=True,parents=True)
S=C.CDLL('libsnappy.so.1')
S.snappy_max_compressed_length.argtypes=[C.c_size_t];S.snappy_max_compressed_length.restype=C.c_size_t
S.snappy_compress.argtypes=[C.c_char_p,C.c_size_t,C.c_void_p,C.POINTER(C.c_size_t)]
S.snappy_compress.restype=C.c_int
N=131069
distance=(src/'yellow24-trip_distance.f64').read_bytes()[:N*8]
pressure=(src/'P-part-0.f32').read_bytes()[:N*4]
assert len(distance)==N*8 and len(pressure)==N*4
pays=[('fare',distance),('pressure',pressure),('mixed',distance[:65540]+pressure[:198767]+distance[4096:160693])]
for label,b in pays:
 out=C.create_string_buffer(S.snappy_max_compressed_length(len(b))); n=C.c_size_t(len(out))
 assert S.snappy_compress(b,len(b),out,C.byref(n))==0
 (p/(label+'.body')).write_bytes(b);(p/(label+'.snappy')).write_bytes(out.raw[:n.value])
 print(label,len(b),n.value,hashlib.sha256(b).hexdigest(),hashlib.sha256(out.raw[:n.value]).hexdigest(),sep='\t')
i=np.arange(N,dtype=np.int64)
tab=pa.table({'distance':pa.array(np.frombuffer(distance,'<f8'),mask=i%53==0),
              'pressure':pa.array(np.frombuffer(pressure,'<f4'),mask=i%61==0),
              'seq':pa.array((i*11371)^(i>>3)),
              'tag':pa.array([('geo/%x/'%(j%1937))+'t'*int(j%20) for j in i])})
for v in ('1.0','2.0'):
 for r,pz in [(65537,131072),(N,524288)]:
  f=p/f'snap-{v}-{pz}.parquet'
  pq.write_table(tab,f,compression='SNAPPY',use_dictionary=False,data_page_version=v,row_group_size=r,data_page_size=pz,write_batch_size=512)
  assert pq.read_table(f).equals(tab)
  print(f.name,f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest(),sep='\t')
