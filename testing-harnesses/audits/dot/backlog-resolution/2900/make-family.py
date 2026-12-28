import contextlib,ctypes,hashlib,io,json,pathlib,runpy,sys
src=pathlib.Path(sys.argv[1]);cd=pathlib.Path(sys.argv[2]);ref=pathlib.Path(sys.argv[3]);dest=pathlib.Path(sys.argv[4]);dest.mkdir(parents=True,exist_ok=True)
# Reuse the exact independently verified reference procedures, not a modified
# frequency table implementation.
argv=sys.argv[:]
try:
 sys.argv=['replay4x8.py',str(src),str(ref)]
 with contextlib.redirect_stdout(io.StringIO()):
  replay=runpy.run_path('/tmp/zs-resume/studies/2898/replay4x8.py')['replay']
finally:sys.argv=argv
lib=ctypes.CDLL(str(cd/'libhtscodecs-reference.so'));libc=ctypes.CDLL(None);libc.free.argtypes=[ctypes.c_void_p];f=lib.rans_compress;f.argtypes=[ctypes.c_void_p,ctypes.c_uint,ctypes.POINTER(ctypes.c_uint),ctypes.c_int];f.restype=ctypes.c_void_p
def encode(p,order):
 n=ctypes.c_uint();buf=ctypes.create_string_buffer(p);ptr=f(buf,len(p),ctypes.byref(n),order);assert ptr
 try:return ctypes.string_at(ptr,n.value)
 finally:libc.free(ptr)
def sha(b):return hashlib.sha256(b).hexdigest()
basis=[];files={}
for x in json.loads(ref.read_text())['rows']:
 if x['method']!=4:continue
 if x['source'] not in files:files[x['source']]=(src/x['source']).read_bytes()
 raw=files[x['source']][x['offset']:x['offset']+x['compressed']];p,r=replay(raw,x['decoded'])
 assert r['exact_replay'] and sha(p)==x['plain_sha'];basis.append((x,raw,p))
rows=[]
def add(group,label,raw,p):
 d,r=replay(raw,len(p));assert d==p and r['exact_replay'] and all(s==1<<23 for s in r['terminal_states'])
 recipe=raw[:9+r['table_bytes']]
 ident=sha(raw);did=sha(p);rid=sha(recipe)
 for key,b in [(ident+'.wire',raw),(did+'.decoded',p),(rid+'.recipe',recipe)]:
  path=dest/key
  if path.exists():assert path.read_bytes()==b
  else:path.write_bytes(b)
 rows.append(dict(group=group,label=label,wire=ident,decoded=did,recipe=rid,wire_bytes=len(raw),decoded_bytes=len(p),recipe_bytes=len(recipe)))
for i,(x,raw,p) in enumerate(basis):
 add('originals',str(i),raw,p)
 for order in (0,1):add('profiles',f'{i}-order{order}',encode(p,order),p)
# Choose three largest actual decoded blocks; controlled version edits copy
# genuine bytes from another actual decoded source, not arbitrary random noise.
large=sorted(basis,key=lambda t:-len(t[2]))[:3]
for i,(x,raw,p) in enumerate(large):
 donor=next(q for _,_,q in basis if q!=p and len(q)>=256)
 for ver in range(1,5):
  v=bytearray(p);at=(ver*9973)%(len(v)-128);v[at:at+128]=donor[ver:ver+128]
  for order in (0,1):add('edits',f'{i}-v{ver}-order{order}',encode(bytes(v),order),bytes(v))
out=dict(rows=rows)
(dest/'manifest.json').write_text(json.dumps(out,indent=2))
print(json.dumps(out,indent=2))
