import ctypes,hashlib,json,pathlib,sys,collections
src=pathlib.Path(sys.argv[1]);cd=pathlib.Path(sys.argv[2]);sp=pathlib.Path(sys.argv[3])
lib=ctypes.CDLL(str(cd/'libhtscodecs-reference.so'));libc=ctypes.CDLL(None);libc.free.argtypes=[ctypes.c_void_p]
P=ctypes.POINTER(ctypes.c_uint);V=ctypes.c_void_p
for name in ('rans_uncompress','rans_uncompress_4x16'):
 f=getattr(lib,name);f.argtypes=[V,ctypes.c_uint,P];f.restype=V
for name in ('rans_compress','rans_compress_4x16'):
 f=getattr(lib,name);f.argtypes=[V,ctypes.c_uint,P,ctypes.c_int];f.restype=V
lib.rans_set_cpu.argtypes=[ctypes.c_int];lib.rans_set_cpu(0)
def call(f,b,*args):
 n=ctypes.c_uint();buf=ctypes.create_string_buffer(b)
 p=f(buf,len(b),ctypes.byref(n),*args)
 if not p:return None
 try:return ctypes.string_at(p,n.value)
 finally:libc.free(p)
def sha(x):return hashlib.sha256(x).hexdigest()
out=[];files={}
for l in sp.read_text().splitlines():
 name,m,off,n,plain,digest=l.split('\t');m=int(m);off=int(off);n=int(n);plain=int(plain)
 if name not in files:files[name]=(src/name).read_bytes()
 raw=files[name][off:off+n];assert sha(raw)==digest
 dec=getattr(lib,'rans_uncompress' if m==4 else 'rans_uncompress_4x16')
 enc=getattr(lib,'rans_compress' if m==4 else 'rans_compress_4x16')
 p=call(dec,raw);assert p is not None and len(p)==plain
 order=raw[0]
 if m==5 and order&8:
  k=1
  while raw[k]&128:k+=1
  k+=1
  order|=raw[k]<<8
 c=call(enc,p,order);assert c is not None
 assert call(dec,c)==p
 out.append(dict(source=name,method=m,offset=off,compressed=n,decoded=plain,original_sha=digest,plain_sha=sha(p),profile=order,recompressed_bytes=len(c),exact=c==raw))
groups=collections.defaultdict(list)
for row in out:groups[row['plain_sha']].append(row)
same_plain_different_wire=[v for v in groups.values() if len({x['original_sha'] for x in v})>1]
summary={}
for key in sorted(set((x['source'],x['method']) for x in out)):
 rows=[x for x in out if (x['source'],x['method'])==key]
 summary['%s/%s'%key]=dict(blocks=len(rows),exact_blocks=sum(x['exact'] for x in rows),compressed=sum(x['compressed'] for x in rows),exact_compressed=sum(x['compressed'] for x in rows if x['exact']),decoded=sum(x['decoded'] for x in rows))
print(json.dumps(dict(summary=summary,same_plain_different_wire_groups=len(same_plain_different_wire),same_plain_different_wire_occurrences=sum(map(len,same_plain_different_wire)),rows=out),indent=2))
