import pathlib,sys,ctypes as C,hashlib,json,struct,collections
import numpy as np
p=pathlib.Path('studies/4273/reference.py').read_text();exec(p[p.index('lib=C.CDLL'):p.index('rows=[]\nfor f in meta:')])
p=pathlib.Path('studies/4274/reference.py').read_text();exec(p[p.index('def roundstep('):p.index('witness=json.loads')])
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for name,dx,dy in [('row',7,1),('column',1,7),('scalar',1,1)]:
 w=2;values=[-32768] if dx*dy==1 else [-32768,-1,0,1,2,32767,12];a=np.array(values,dtype='=i8').reshape(dy,dx).copy();raw=a.astype('>i2').tobytes();buf=C.create_string_buffer(a.size*32+4096);n=L(len(buf));st=I()
 rc=lib.fits_hcompress64(P(a.ctypes.data),dx,dy,0,C.cast(buf,P),C.byref(n),C.byref(st));assert rc==0 and st.value==0
 wire=buf.raw[:n.value];co,mag,_=coefficients(wire);assert np.array_equal(a,mag);assert (co if dx*dy==1 else inverse(co)).astype('>i2').tobytes()==raw
 (out/(name+'.bin')).write_bytes(wire);rows.append(dict(file=name+'.bin',width=w,shape=[dx,dy],count=dx*dy,wireBytes=len(wire),wireSHA=sha(wire),decodedSHA=sha(raw),planes=list(wire[22:25])))
print(json.dumps(rows,separators=(',',':')))
