import json,hashlib,pathlib,struct,sys
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
def glb(d,b):
 j=json.dumps(d,separators=(',',':')).encode();j+=b' '*(-len(j)%4);b+=b'\0'*(-len(b)%4)
 return b'glTF'+struct.pack('<II',2,12+8+len(j)+8+len(b))+struct.pack('<II',len(j),0x4e4f534a)+j+struct.pack('<II',len(b),0x004e4942)+b
s=json.loads((root/'SimpleSparseAccessor--SimpleSparseAccessor.gltf').read_bytes())
b=(root/('SimpleSparseAccessor--'+s['buffers'][0].pop('uri'))).read_bytes()
(out/'sparse-source-derived.glb').write_bytes(glb(s,b))
# Independent matrix control: two uint16 MAT3; each physical column has 2
# padding bytes, omitted after the last column of final matrix.
raw=bytearray();semantic=bytearray()
for i in range(6):
 p=struct.pack('<HHH',i*3+1,i*3+2,i*3+3);semantic.extend(p);raw.extend(p)
 if i<5:raw.extend(b'XY')
d={'asset':{'version':'2.0'},'buffers':[{'byteLength':len(raw)}],'bufferViews':[{'buffer':0,'byteLength':len(raw)}],'accessors':[{'bufferView':0,'componentType':5123,'count':2,'type':'MAT3'}]}
(out/'matrix-pad-control.glb').write_bytes(glb(d,raw))
r=[]
for p in sorted(out.glob('*.glb')):r.append({'name':p.name,'sha':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size})
print(json.dumps({'fixtures':r,'matrixAccessorSHA':hashlib.sha256(semantic).hexdigest()},sort_keys=True,indent=2))
