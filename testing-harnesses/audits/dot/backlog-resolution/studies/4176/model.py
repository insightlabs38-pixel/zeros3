import json,pathlib,sys,hashlib,numpy as np
root=pathlib.Path(sys.argv[1]);mf=json.loads(pathlib.Path(sys.argv[2]).read_text());sha=lambda b:hashlib.sha256(b).hexdigest()
out=[]
for q in mf:
 if q['filter']!='QUATERNION':continue
 x=(root/q['prefilter']).read_bytes();w=(root/q['wasm']).read_bytes();r=(root/q['reference']).read_bytes()
 assert sha(x)==q['prefilterSHA'] and sha(w)==q['wasmSHA'] and sha(r)==q['referenceSHA']
 a=np.frombuffer(x,dtype='<i2').reshape(-1,4).astype(np.int32);s=(a[:,3]|3).astype(np.float32);v=a[:,:3].astype(np.float32);u,y,z=v.T
 ww=(s*s+s*s)-(u*u+(y*y+z*z));ww=np.maximum(ww,np.float32(0))
 implicit=np.sqrt(ww);scale=np.float32(32767)/np.sqrt(np.float32(2));ss=scale/s
 values=np.stack([implicit,u,y,z],axis=1)*ss[:,None]
 # f32x4_add with a large integer is ties-to-even for this range,
 # compare both the low16 bit formulation and independent rint.
 snapped=(values+np.float32(3<<22)).view(np.uint32).astype(np.uint16).view(np.int16)
 rounded=np.rint(values).astype(np.int16)
 assert np.array_equal(snapped,rounded)
 actual=np.empty_like(snapped)
 ix=(a[:,3,None]+np.arange(4)[None,:])&3
 np.put_along_axis(actual,ix,rounded,axis=1)
 b=actual.astype('<i2').tobytes();d=actual.astype(np.int32)-np.frombuffer(w,dtype='<i2').reshape(-1,4).astype(np.int32)
 out.append(dict(name=q['name'],count=q['count'],wasmExact=b==w,scalarExact=b==r,sha=sha(b),wasmSHA=sha(w),referenceSHA=sha(r),differences=int(np.count_nonzero(d)),maxDiff=int(np.max(np.abs(d)))))
print(json.dumps(out,indent=2))
assert all(q['wasmExact'] for q in out)
