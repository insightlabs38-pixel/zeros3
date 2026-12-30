import ctypes as C,pathlib,sys,hashlib,json,struct,collections
import numpy as np
exec(pathlib.Path('studies/4178/reference.py').read_text().split('result=[]\nfor p in sorted',1)[0])
p=pathlib.Path('studies/4268/reference.py').read_text();exec(p[p.index('def decode('):p.index('for f in mf:')])
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;LL=C.c_longlong;P=C.c_void_p;CP=C.c_char_p
lib.ffopen.argtypes=[C.POINTER(P),CP,I,C.POINTER(I)];lib.ffmahd.argtypes=[P,I,C.POINTER(I),C.POINTER(I)];lib.ffpscl.argtypes=[P,C.c_double,C.c_double,C.POINTER(I)];lib.ffgpv.argtypes=[P,I,LL,LL,P,P,C.POINTER(I),C.POINTER(I)];lib.ffclos.argtypes=[P,C.POINTER(I)]
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();rows=[]
mf=json.loads(pathlib.Path('studies/4269/out/result.json').read_text())
for f in mf:
 if f['file']=='long-plio.fits':continue # actual old 15-bit line extent cannot encode this one
 b=(src/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];h=next(q for q in parse(b) if q['zimage']);assert h['tableRows']==1 and h['rowBytes']==8 and h['heapOffset']==8
 old=b[f['offset']:f['offset']+f['wireBytes']];n=len(old)//2-4;assert 3<n<32768
 # Old three-word LL header: two zero non-input metadata words, positive
 # total word count in word3. The same original instruction stream follows.
 legacy=struct.pack('>HHH',0,0,n)+old[14:]
 assert len(legacy)==2*n
 hdr=bytearray(b[:h['data']]);at=next(i for i in range(h['head'],h['data'],80) if hdr[i:i+8]==b'PCOUNT  ')
 hdr[at:at+80]=f'PCOUNT  = {len(legacy):>20}'.ljust(80).encode()
 data=struct.pack('>ii',n,0)+legacy;data+=bytes((-len(data))%2880);z=bytes(hdr)+data
 dst=out/f['file'];dst.write_bytes(z);q=next(q for q in parse(z) if q['zimage']);assert q['heapBytes']==len(legacy) and q['data']==h['data']
 # Independent published operator decoder from original unchanged op stream.
 decoded,_=decode(old,f['count']);raw=np.asarray(decoded,dtype='>u'+str(f['width'])).tobytes();assert sha(raw)==f['decodedSHA']
 # Full independent CFITSIO reads the legal historical form as an image.
 st=I();p=P();typ=I();lib.ffopen(C.byref(p),str(dst).encode(),0,C.byref(st));assert st.value==0
 lib.ffmahd(p,2,C.byref(typ),C.byref(st));assert st.value==0;lib.ffpscl(p,1.,0.,C.byref(st));assert st.value==0
 arr=np.empty(f['count'],dtype='=u'+str(f['width']));anynul=I()
 lib.ffgpv(p,{1:11,2:21,4:31}[f['width']],1,len(arr),None,P(arr.ctypes.data),C.byref(anynul),C.byref(st));assert st.value==0
 lib.ffclos(p,C.byref(st));assert st.value==0 and arr.astype('>u'+str(f['width'])).tobytes()==raw
 rows.append(dict(file=f['file'],sourceSHA=sha(z),offset=h['data']+8,wireBytes=len(legacy),width=f['width'],count=f['count'],wireSHA=sha(legacy),decodedSHA=f['decodedSHA']))
print(json.dumps(rows,separators=(',',':')))
