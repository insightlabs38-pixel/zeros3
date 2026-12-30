"""Actual source-equivalent GRIB2 CCSDS AEC external payload proof."""
import pathlib,sys,json,hashlib,struct,math,ctypes as C,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
lib=C.CDLL('libaec.so.0')
class Stream(C.Structure):
 _fields_=[('next_in',C.c_void_p),('avail_in',C.c_size_t),('total_in',C.c_size_t),('next_out',C.c_void_p),('avail_out',C.c_size_t),('total_out',C.c_size_t),('bits_per_sample',C.c_uint),('block_size',C.c_uint),('rsi',C.c_uint),('flags',C.c_uint),('state',C.c_void_p)]
lib.aec_buffer_decode.argtypes=[C.POINTER(Stream)];lib.aec_buffer_decode.restype=C.c_int;lib.aec_buffer_encode.argtypes=[C.POINTER(Stream)];lib.aec_buffer_encode.restype=C.c_int
def aec_call(z,n,width,block,rsi,flags,decode):
 ib=C.create_string_buffer(z);ob=C.create_string_buffer(n);st=Stream(C.cast(ib,C.c_void_p),len(z),0,C.cast(ob,C.c_void_p),n,0,width,block,rsi,flags,None)
 status=(lib.aec_buffer_decode if decode else lib.aec_buffer_encode)(C.byref(st));assert status==0,(status,st.total_in,st.total_out)
 return ob.raw[:st.total_out],int(st.total_in)
def signmag(b):
 n=u(b);s=1<<(8*len(b)-1);return -(n&(s-1)) if n&s else n
rows=[]
for q in json.load(open('studies/4407/out/result.json')):
 if q['status']!='exact' or q['packingType']!='grid_ccsds':continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];m=messages(b)[0][0];f=m['fields'][0];ss={s['offset']:b[s['offset']:s['offset']+s['length']] for s in m['sections']};rep=ss[f['representation']];wire=ss[f['data']][5:];assert len(rep)==25 and f['packing']==42
 ref=struct.unpack('>f',rep[11:15])[0];E=signmag(rep[15:17]);D=signmag(rep[17:19]);width=rep[19];flags=rep[21];block=rep[22];rsi=u(rep[23:25]);count=f['values'];assert flags==14 and width>0
 samples=1 if width<=8 else 2 if width<=16 else 3 if width<=24 and flags&2 else 4
 raw,used=aec_call(wire,count*samples,width,block,rsi,flags,True);assert len(raw)==count*samples
 x=np.asarray([u(raw[i:i+samples]) for i in range(0,len(raw),samples)],dtype=np.uint32);assert np.all(x<1<<width)
 v=(np.ldexp(x.astype(np.float64),E)+ref)*10.0**(-D)
 g=e.codes_new_from_message(b)
 try:
  ext=np.asarray(e.codes_get_array(g,'values'),dtype='>f8');assert sha(ext.tobytes())==q['valueSHA']
  if f['bitmapType']==0:
   bitmap=np.unpackbits(np.frombuffer(ss[f['bitmapRef']][6:],dtype=np.uint8))[:f['points']].astype(bool);assert int(bitmap.sum())==count;assert np.array_equal(ext[bitmap],v);full=np.full(len(bitmap),e.codes_get(g,'missingValue'),dtype=np.float64);full[bitmap]=v
  else:assert f['bitmapType']==255;full=v
  assert sha(full.astype('>f8').tobytes())==q['valueSHA'],(q['file'],width,flags,ref,E,D,int(np.count_nonzero(full!=ext)),full[:8],ext[:8])
 finally:e.codes_release(g)
 new,consumed=aec_call(raw,len(raw)*2+65536,width,block,rsi,flags,False);assert consumed==len(raw)
 rows.append(dict(file=q['file'],sourceSHA=q['wireSHA'],wireOffset=f['data']+5,wireBytes=len(wire),wireSHA=sha(wire),width=width,flags=flags,block=block,rsi=rsi,count=count,ref=ref,binary=E,decimal=D,codeSHA=sha(x.astype('>u4').tobytes()),valueSHA=sha(v.astype('>f8').tobytes()),originalReencode=(new==wire),reencodedBytes=len(new),externalConsumed=used))
print(json.dumps({'rows':rows,'samples':sum(r['count'] for r in rows),'wireBytes':sum(r['wireBytes'] for r in rows),'exactReencode':sum(r['originalReencode'] for r in rows)},separators=(',',':')))
