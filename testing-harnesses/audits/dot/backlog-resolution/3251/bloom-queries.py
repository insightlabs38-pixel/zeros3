import pathlib,sys,json,struct,hashlib,ctypes,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);s=pathlib.Path('studies/3246/project.py').read_text();exec(s[:s.index('base=pathlib.Path(sys.argv[1])')]);lib=ctypes.CDLL('libxxhash.so.0');lib.XXH64.argtypes=[ctypes.c_void_p,ctypes.c_size_t,ctypes.c_uint64];lib.XXH64.restype=ctypes.c_uint64;salts=[0x47b6137b,0x44974d91,0x8824ad5b,0xa2b7289d,0x705495c7,0x2df1424b,0x9efc4947,0x5c6bfb31];out=[]
for p in sorted(root.glob('*.parquet')):
 b=p.read_bytes();n=struct.unpack_from('<I',b,len(b)-8)[0];r=Reader(b,len(b)-8-n);f=r.st()
 for gi,g in enumerate(val(f,4)[1]):
  for ci,c in enumerate(val(g,1)[1]):
   md=val(c,3);off=val(md,14);r=Reader(b,off);h=r.st();n=val(h,1);bits=b[r.at:r.at+n];vals=sorted({x for x in pq.ParquetFile(p).read_row_group(gi).column(ci).to_pylist() if x is not None});qs=[]
   for text in vals+[f'absent-projection-{j}'for j in range(1000)]+vals:
    raw=text.encode('utf8');hh=lib.XXH64(raw,len(raw),0);block=((hh>>32)*(len(bits)//32))>>32;w=struct.unpack_from('<8I',bits,block*32);v=hh&0xffffffff;may=all(a&(1<<(((v*z)&0xffffffff)>>27))for a,z in zip(w,salts));assert text not in vals or may
    qs.append(dict(text=text,hash=f'{hh:016x}',block=block,may=may))
   out.append(dict(file=p.name,sha=sha(b),group=gi,column=ci,offset=off,header_bytes=r.at-off,bitset_bytes=n,declared_length=val(md,15)if 15 in md else None,header_sha=sha(b[off:r.at]),queries=qs))
print(json.dumps(out,indent=2))
