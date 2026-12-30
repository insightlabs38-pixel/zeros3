"""Valid custom T.87 preset controls, public C ABI, external validation only."""
import ctypes as c, pathlib,sys,json,hashlib
import numpy as np, jpeg_ls
base=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
libpath=next((base/'zs-jls4306/vendor').glob('_CharLS*.so'));lib=c.CDLL(str(libpath))
lib.charls_get_version_string.restype=c.c_char_p
class Frame(c.Structure):_fields_=[('width',c.c_uint32),('height',c.c_uint32),('bits',c.c_int32),('components',c.c_int32)]
class Preset(c.Structure):_fields_=[('maximum',c.c_int32),('t1',c.c_int32),('t2',c.c_int32),('t3',c.c_int32),('reset',c.c_int32)]
def bind(name,params,res=c.c_int):
    f=getattr(lib,'charls_jpegls_encoder_'+name);f.argtypes=params;f.restype=res;return f
P=c.c_void_p;Z=c.c_size_t
create=bind('create',[],P);destroy=bind('destroy',[P],None)
frame=bind('set_frame_info',[P,c.POINTER(Frame)])
preset=bind('set_preset_coding_parameters',[P,c.POINTER(Preset)])
destination=bind('set_destination_buffer',[P,P,Z])
encode=bind('encode_from_buffer',[P,P,Z,c.c_uint32])
written=bind('get_bytes_written',[P,c.POINTER(Z)])
near=bind('set_near_lossless',[P,c.c_int32])
def check(x):assert x==0,x
def produce(a,bits,p,delta=0):
    h,w=a.shape;raw=a.tobytes();enc=create();assert enc
    try:
        check(frame(enc,c.byref(Frame(w,h,bits,1))))
        check(preset(enc,c.byref(Preset(*p))))
        if delta:check(near(enc,delta))
        src=c.create_string_buffer(raw);dest=c.create_string_buffer(4*len(raw)+4096);check(destination(enc,dest,len(dest)));check(encode(enc,src,len(raw),w*a.itemsize))
        n=Z();check(written(enc,c.byref(n)));return dest.raw[:n.value]
    finally:destroy(enc)
sha=lambda b:hashlib.sha256(b).hexdigest()
original=(base/'zs-jls4311/MR_small_16.raw').read_bytes()
mr=np.frombuffer(original,dtype='<u2').reshape(64,64);rng=np.random.default_rng(4317);rows=[]
cases=[
('mr_custom_reset',mr,12,(4095,8,35,90,17),0),
('mr_custom_max',mr,12,(2500,5,12,31,64),0),
('odd_range',rng.integers(0,218,(39,47),dtype=np.uint8),8,(217,4,9,33,19),0),
('even_range',rng.integers(0,218+1,(39,47),dtype=np.uint8),8,(218,4,9,33,19),0),
('small_range',rng.integers(0,14,(31,35),dtype=np.uint8),4,(13,2,3,5,7),0),
('threshold_equal',rng.integers(0,256,(31,35),dtype=np.uint8),8,(255,3,3,3,15),0),
('full16_custom',rng.integers(0,65536,(31,35),dtype=np.uint16),16,(65535,11,75,430,255),0),
('low16_custom',rng.integers(0,1001,(31,35),dtype=np.uint16),16,(1000,4,15,60,64),0),
('near',mr,12,(4095,8,35,90,64),2)]
for name,a,bits,p,n in cases:
    raw=a.tobytes()
    try:b=produce(a,bits,p,n)
    except AssertionError as err:rows.append(dict(name=name,preset=p,producerRefused=str(err)));continue
    q=jpeg_ls.decode(np.frombuffer(b,dtype='u1')).astype(a.dtype);err=int(np.max(np.abs(q.astype('i4')-a.astype('i4'))))
    if err>n:
        rows.append(dict(name=name,preset=p,near=n,externalDecodedMismatch=err,rawSHA=sha(raw),wireSHA=sha(b),externalDecodedSHA=sha(q.tobytes())));continue
    (out/(name+'.jls')).write_bytes(b);(out/(name+'.raw')).write_bytes(raw)
    rows.append(dict(name=name,file=name+'.jls',raw=name+'.raw',width=a.shape[1],height=a.shape[0],bits=bits,word=a.itemsize,preset=p,near=n,maxError=err,wireSHA=sha(b),rawSHA=sha(raw),wireBytes=len(b),rawBytes=len(raw),externalDecodedSHA=sha(q.tobytes()),sourceSHA=sha(original) if a is mr else None))
print(json.dumps(dict(version=lib.charls_get_version_string().decode(),rows=rows),separators=(',',':')))
