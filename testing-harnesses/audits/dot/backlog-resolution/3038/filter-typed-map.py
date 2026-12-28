import pathlib,sys,json,struct,hashlib,zstandard,numpy as np
zd=zstandard.ZstdDecompressor()
def sha(b):return hashlib.sha256(b).hexdigest()
def chunks(b):
 pos=0;ret=[]
 while pos<len(b):
  start=pos;n=struct.unpack_from('<Q',b,pos)[0];pos+=8;parts=[]
  for j in range(n):
   o,w,m=struct.unpack_from('<III',b,pos);pos+=12;meta=b[pos:pos+m];pos+=m;data=b[pos:pos+w];pos+=w;parts.append((o,meta,data))
  ret.append((start,pos,parts))
 assert pos==len(b);return ret

def component_zstd(m,d):
 nm,nd,mo,mw,do,dw=struct.unpack('<6I',m);assert (nm,nd)==(1,1) and mw+dw==len(d);prior=zd.decompress(d[:mw],max_output_size=mo);data=zd.decompress(d[mw:],max_output_size=do);assert len(prior)==mo and len(data)==do;return prior,data

def bitinv(v,w):
 out=b''
 for start in range(0,len(v),8192):
  p=v[start:start+8192];full=len(p)//(w*8)*(w*8);part=p[:full];q=np.unpackbits(np.frombuffer(part,dtype='u1').reshape(w*8,-1),axis=1,bitorder='little').T.copy();out+=np.packbits(q,axis=1,bitorder='little').tobytes()+p[full:]
 return out
root=pathlib.Path(sys.argv[1]);p=next((root/'__fragments').iterdir());oracle=json.load(open('studies/3037/out/result.json'));raws={4:chunks((p/'a0.tdb').read_bytes()),8:chunks((p/'a3.tdb').read_bytes())};out=[]
for i,field in enumerate(oracle['fields']):
 name,width=field['name'],field['width'];b=(p/f'a{i}.tdb').read_bytes();rows=[];allraw=b''
 for j,((start,end,parts),(_,_,refs)) in enumerate(zip(chunks(b),raws[width])):
  assert len(parts)==len(refs);decoded=b'';entries=[]
  for k,((n,m,d),(rn,rm,expected)) in enumerate(zip(parts,refs)):
   assert n==rn==len(expected) and not rm;prior=b'';check=[]
   if name.startswith('raw'):assert not m;v=d
   elif name.startswith('byte'):
    prior,payload=component_zstd(m,d);assert prior==struct.pack('<II',1,n);v=np.frombuffer(payload,dtype='u1').reshape(width,-1).T.copy().tobytes()
   elif name.startswith('bit'):
    prior,payload=component_zstd(m,d);tail=n%8;assert prior==struct.pack('<III',2,n-tail,tail) if tail else prior==struct.pack('<II',1,n);v=bitinv(payload,width)
   elif name=='sha_zstd':
    prior,v=component_zstd(m,d);assert struct.unpack_from('<IIQ',prior)==(0,1,n) and len(prior)==48;assert prior[16:]==hashlib.sha256(v).digest();check=['uncompressed data']
   elif name=='zstd_sha':
    nm,nd=struct.unpack_from('<II',m);ml,dl=struct.unpack_from('<Q',m,8)[0],struct.unpack_from('<Q',m,48)[0];prior=m[88:];assert (nm,nd)==(1,1) and ml==len(prior)==16 and dl==len(d);assert m[16:48]==hashlib.sha256(prior).digest() and m[56:88]==hashlib.sha256(d).digest();assert struct.unpack('<4I',prior)==(0,1,n,len(d));v=zd.decompress(d,max_output_size=n);check=['compression metadata','compressed data']
   else:raise AssertionError(name)
   assert v==expected;decoded+=v;entries.append(dict(chunk=k,original=n,wire=len(d),metadata=len(m),prior=prior.hex(),decoded_sha=sha(v),verified_checksum_parts=check))
  assert sha(decoded)==field['tiles'][j];allraw+=decoded;rows.append(dict(tile=j,byte_range=[start,end],chunks=entries,decoded_sha=sha(decoded)))
 assert sha(allraw)==field['sha'];out.append(dict(field=name,width=width,wire_bytes=len(b),tiles=rows))
print(json.dumps(out,indent=2))
