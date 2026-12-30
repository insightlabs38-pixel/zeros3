import pathlib,sys,ctypes as C,hashlib,json,struct,random,collections
import numpy as np
p=pathlib.Path('studies/4273/reference.py').read_text();exec(p[p.index('lib=C.CDLL'):p.index('rows=[]\nfor f in meta:')])
# Entropy parsing is unchanged by scale=1; normalize only header in the
# independent reference before decoding coefficients, not in stored fixture.
p=pathlib.Path('studies/4274/reference.py').read_text();exec(p[p.index('def roundstep('):p.index('witness=json.loads')])
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
cases=[('byte-odd',1,5,3,[0,1,255,127,128,254,32,0,15,127,128,1,255,0,6]),
 ('signed16-corner',2,2,2,[-32768,32767,-1,0]),
 ('signed32-odd',4,7,5,[-(1<<31),(1<<31)-1,-1,0,1]*7)]
rows=[]
for name,w,dx,dy,values in cases:
 a=np.asarray(values,dtype='=i8').reshape(dy,dx).copy();raw=a.astype('>u1' if w==1 else '>i'+str(w)).tobytes();buf=C.create_string_buffer(a.size*32+4096);n=L(len(buf));st=I()
 rc=lib.fits_hcompress64(P(a.ctypes.data),dx,dy,1,C.cast(buf,P),C.byref(n),C.byref(st));assert rc==0 and st.value==0
 wire=buf.raw[:n.value];assert struct.unpack_from('>i',wire,10)[0]==1
 normalized=wire[:10]+bytes(4)+wire[14:];co,mag,_=coefficients(normalized);assert np.array_equal(a,mag);decoded=inverse(co).astype('>u1' if w==1 else '>i'+str(w)).tobytes();assert decoded==raw
 old=(pathlib.Path(sys.argv[2])/(name+'.bin')).read_bytes();assert normalized==old
 (out/(name+'.bin')).write_bytes(wire);rows.append(dict(file=name+'.bin',width=w,shape=[dx,dy],count=dx*dy,wireBytes=len(wire),wireSHA=sha(wire),decodedSHA=sha(raw),normalizedMatchesScaleZero=True))
print(json.dumps(rows,separators=(',',':')))
