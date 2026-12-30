import pathlib,sys,json,ctypes,ctypes.util,importlib.util
import pyorc,pyarrow as pa,pyarrow.orc as orc,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('float4018',base/'4018/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);j=x.j
old=j.decode;lib=ctypes.CDLL(ctypes.util.find_library('lz4'));lib.LZ4_decompress_safe.argtypes=[ctypes.c_void_p,ctypes.c_void_p,ctypes.c_int,ctypes.c_int];lib.LZ4_decompress_safe.restype=ctypes.c_int;stats={'compressed':0,'original':0,'decoded':0}
def decode(raw,kind,block):
 if kind!=4:return old(raw,kind,block)
 assert 0<block<=1<<20;p=0;out=[];orig=0;nchunks=0
 while p<len(raw):
  assert p+3<=len(raw);h=int.from_bytes(raw[p:p+3],'little');p+=3;n=h>>1;assert n>0 and p+n<=len(raw);b=raw[p:p+n];p+=n;nchunks+=1
  if h&1:q=b;orig+=1;stats['original']+=1
  else:
   dest=ctypes.create_string_buffer(block);src=ctypes.create_string_buffer(b);size=lib.LZ4_decompress_safe(src,dest,len(b),block);assert 0<size<=block;q=dest.raw[:size];stats['compressed']+=1
  assert len(q)<=block;stats['decoded']+=len(q);out.append(q)
 return b''.join(out),nchunks,orig
j.decode=decode

def main(root):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);t=pq.read_table(base/'3947/out/observations-derived.parquet').slice(0,50000);names=t.column_names;schema='struct<'+','.join(f'{n}:'+('float'if pa.types.is_float32(t.schema.field(n).type)else 'double')for n in names)+'>';rows=[tuple(v[n]for n in names)for v in t.to_pylist()];cases=[];refusals=[]
 for producer,stride in [('pyorc',0),('pyorc',4096),('arrow',4096)]:
  p=root/f'{producer}-{stride}-lz4.orc'
  try:
   if producer=='pyorc':
    with p.open('wb')as fd:
     with pyorc.Writer(fd,schema,row_index_stride=stride,compression=pyorc.CompressionKind.LZ4,compression_block_size=65536,stripe_size=262144)as w:w.writerows(rows)
   else:orc.write_table(t,p,stripe_size=262144,compression='lz4',compression_block_size=65536,row_index_stride=stride,batch_size=1024)
  except (NotImplementedError,ValueError,pa.ArrowException)as e:refusals.append({'producer':producer,'stride':stride,'type':type(e).__name__});continue
  with p.open('rb')as fd:assert list(pyorc.Reader(fd))==rows
  assert orc.ORCFile(p).read().equals(t);got=x.inspect(p);assert got['codec']==4;cases.append(got)
 print(json.dumps({'files':cases,'decoderGeometry':stats,'producerRefusals':refusals},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
