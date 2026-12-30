import ctypes as C,struct,pathlib,sys,hashlib,json,math
out=pathlib.Path(sys.argv[1]);out.parent.mkdir(parents=True,exist_ok=True)
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffinit.argtypes=[C.POINTER(P),CP,C.POINTER(I)];lib.ffcrim.argtypes=[P,I,I,C.POINTER(C.c_long),C.POINTER(I)];lib.ffcrtb.argtypes=[P,I,L,I,C.POINTER(CP),C.POINTER(CP),C.POINTER(CP),CP,C.POINTER(I)]
lib.ffprec.argtypes=[P,CP,C.POINTER(I)];lib.ffptbb.argtypes=[P,L,L,L,P,C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
f=P();st=I()
def ok():assert st.value==0,st.value
lib.ffinit(C.byref(f),('!'+str(out)).encode(),C.byref(st));ok()
names=['raw_b','raw_i','raw_j','raw_k','raw_e','raw_d','uint64_conv','scaled_i','scaled_e']
forms=['1B','1I','1J','1K','1E','1D','1K','1I','1E'];n=12
metadata={'TNULL1':'255','TNULL2':'-32768','TNULL3':'-2147483648','TNULL4':'-9223372036854775808','TZERO7':'9223372036854775808','TSCAL7':'1','TNULL8':'-32768','TSCAL8':'3','TZERO8':'0.4','TSCAL9':'0.125','TZERO9':'-2.5'}
value_sets=[
 [0,1,127,128,254,255,17,23,42,0,1,255],
 [-32768,-32767,-1,0,1,32767,3,4,-2,99,5,7],
 [-2147483648,-2147483647,-1,0,1,2147483647,3,4,-2,99,5,7],
 [-9223372036854775808,-9223372036854775807,-1,0,1,9223372036854775807,1<<53,(1<<53)+1,-(1<<53)-1,99,5,7],
 [0,0x80000000,0x3f800000,0x7f800000,0xff800000,0x7fc00001,0x7fa00001,1,0x80000001,0x7f7fffff,0x00800000,0xffc00002],
 [0,1<<63,0x3ff0000000000000,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000001,0x7ff4000000000001,1,(1<<63)+1,0x7fefffffffffffff,0x0010000000000000,0xfff8000000000002],
 [-9223372036854775808,-9223372036854775807,-1,0,1,9223372036854775807,1<<53,(1<<53)+1,-(1<<53)-1,99,5,7],
 [-32768,-32767,-1,0,1,32767,3,4,-2,99,5,7],
 [0,0x80000000,0x3f800000,0x7f800000,0xff800000,0x7fc00001,0x7fa00001,1,0x80000001,0x7f7fffff,0x00800000,0xffc00002]]
codes=['B','h','i','q','I','Q','q','h','I'];raw=[]
try:
 lib.ffcrim(f,8,0,None,C.byref(st));ok()
 ns=(CP*len(names))(*[x.encode() for x in names]);fs=(CP*len(forms))(*[x.encode() for x in forms]);us=(CP*len(forms))(*[b'' for x in forms])
 lib.ffcrtb(f,2,n,len(forms),ns,fs,us,b'RAW_NUMERIC_CONTROLS',C.byref(st));ok()
 for key,v in metadata.items():
  card=f'{key:<8}= {v:>20}'.ljust(80).encode();lib.ffprec(f,card,C.byref(st));ok()
 for i in range(n):
  b=b''.join(struct.pack('>'+c,v[i]) for c,v in zip(codes,value_sets));a=C.create_string_buffer(b);lib.ffptbb(f,i+1,1,len(b),C.cast(a,P),C.byref(st));ok();raw.append(b)
finally:lib.ffclos(f,C.byref(st));ok()
b=out.read_bytes();end=next(i for i in range(2880,len(b),80) if b[i:i+8]==b'END     ');data=((end+80+2879)//2880)*2880;assert b[data:data+sum(map(len,raw))]==b''.join(raw),(len(b),len(raw[0]),data)
print(json.dumps(dict(file=out.name,sha=hashlib.sha256(b).hexdigest(),bytes=len(b),rows=n,dataOffset=data,rowBytes=len(raw[0]),metadata=metadata,rawSHA=hashlib.sha256(b''.join(raw)).hexdigest()),separators=(',',':')))
