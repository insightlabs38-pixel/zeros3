import ctypes,hashlib,json,pathlib,sys,collections
src=pathlib.Path(sys.argv[1]);libdir=pathlib.Path(sys.argv[2]);ref=pathlib.Path(sys.argv[3]);dest=pathlib.Path(sys.argv[4]);dest.mkdir(parents=True,exist_ok=True)
lib=ctypes.CDLL(str(libdir/'libhtscodecs-reference.so'));libc=ctypes.CDLL(None);libc.free.argtypes=[ctypes.c_void_p]
V=ctypes.c_void_p;P=ctypes.POINTER(ctypes.c_uint)
for name in ('rans_uncompress','rans_uncompress_4x16'):
 f=getattr(lib,name);f.argtypes=[V,ctypes.c_uint,P];f.restype=V
enc=lib.rans_compress_4x16;enc.argtypes=[V,ctypes.c_uint,P,ctypes.c_int];enc.restype=V
dec=lib.rans_uncompress_to_4x16;dec.argtypes=[V,ctypes.c_uint,V,P];dec.restype=V
lib.rans_set_cpu.argtypes=[ctypes.c_int];lib.rans_set_cpu(0)
def sha(p):return hashlib.sha256(p).hexdigest()
def alloc(fn,p,*args):
 n=ctypes.c_uint();buf=ctypes.create_string_buffer(p);ptr=fn(buf,len(p),ctypes.byref(n),*args);assert ptr
 try:return ctypes.string_at(ptr,n.value)
 finally:libc.free(ptr)
rows=json.loads(ref.read_text())['rows']
# Actual distinct high-volume, low alphabet, small and stripe sources.
chosen=[max(rows,key=lambda x:x['decoded']),max((r for r in rows if r['method']==5),key=lambda x:x['decoded']),next(r for r in rows if r['method']==5 and r['profile']==0xa0 and r['decoded']>=100),next(r for r in rows if r['method']==5 and r['profile']&8),next(r for r in rows if r['method']==5 and r['profile']==0xe0)]
profiles=[0,1,4,5,0x80,0x81,0x40,0x41,0xc0,0xc1,0x84,0x85,0xc4,0xc5,0x8|(4<<8)|1,0x8|(3<<8),0x8|(7<<8)|1,0x10,0x11]
out=[]
for i,x in enumerate(chosen):
 raw=(src/x['source']).read_bytes()[x['offset']:x['offset']+x['compressed']]
 p=alloc(getattr(lib,'rans_uncompress' if x['method']==4 else 'rans_uncompress_4x16'),raw)
 assert sha(p)==x['plain_sha'];p=p[:65536]
 for mode in profiles:
  b=alloc(enc,p,mode)
  n=ctypes.c_uint(len(p));buf=ctypes.create_string_buffer(b);target=ctypes.create_string_buffer(len(p));ptr=dec(buf,len(b),target,ctypes.byref(n));assert ptr and n.value==len(p) and target.raw==p
  h=sha(b);dest.joinpath(h+'.rans').write_bytes(b)
  out.append(dict(source=x['source'],source_offset=x['offset'],source_slice=len(p),id=i,requested_profile=mode,observed_flags=b[0],compressed=len(b),decoded=len(p),wire_sha=h,plain_sha=sha(p)))
print(json.dumps(out,indent=2))
(dest/'manifest.json').write_text(json.dumps(out,indent=2))
