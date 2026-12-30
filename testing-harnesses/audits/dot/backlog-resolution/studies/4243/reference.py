import hashlib,io,json,math,pathlib,struct,sys
import laspy,lazrs,numpy as np
import importlib.util
spec=importlib.util.spec_from_file_location('laz_encoder',pathlib.Path(__file__).resolve().parents[1]/'4241'/'reference.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);encode=m.encode
root,out=map(pathlib.Path,sys.argv[1:3]);out.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
manifest=json.loads(pathlib.Path('studies/4239/out/result.json').read_text())
groups={}
for f in manifest:groups.setdefault(f['source'],{})[f['variant']]=f
rows=[]
for i,(source,group) in enumerate(groups.items()):
 if group['base']['format'] not in (6,7,8):continue
 for name,variants in [('pair',['base','classification']),('reorder',['append','base','intensity']),('repeat',['base','base'])]:
  fs=[group[v] for v in variants];inputs=[];prefixes=[];pieces=[];table=[];decoded=[]
  for f in fs:
   p=root/f['file'];raw=p.read_bytes();assert sha(raw)==f['wireSHA'];h=laspy.read(p,laz_backend=laspy.LazBackend.Lazrs);decoded.append(h.points.array)
   off=struct.unpack_from('<I',raw,96)[0];assert raw[25]==4 and raw[104]&63 in (6,7,8)
   assert struct.unpack_from('<Q',raw,227)[0]==0 and struct.unpack_from('<Q',raw,235)[0]==0 and struct.unpack_from('<I',raw,243)[0]==0
   assert raw[107:131]==bytes(24)
   pos=375;nv=struct.unpack_from('<I',raw,100)[0];laszip=[]
   for j in range(nv):
    ln=struct.unpack_from('<H',raw,pos+20)[0];user=raw[pos+2:pos+18].rstrip(b'\0');ident=struct.unpack_from('<H',raw,pos+18)[0]
    if user==b'laszip encoded' and ident==22204:laszip.append(pos+54)
    elif not (user==b'LASF_Spec' and ident==4):raise ValueError('unsupported VLR policy '+str((user,ident)))
    pos+=54+ln
   assert pos<=off and len(laszip)==1
   z=laszip[0];assert struct.unpack_from('<H',raw,z)[0]==3;prefix=bytearray(raw[:off+8]);width=struct.unpack_from('<H',prefix,105)[0];t=struct.unpack_from('<q',raw,off)[0]
   # Same original header semantics except aggregate bounds/counts and table pointer.
   ident=bytearray(prefix);ident[179:227]=bytes(48);ident[247:375]=bytes(128);ident[off:off+8]=bytes(8);ident[z+12:z+16]=bytes(4)
   prefixes.append(bytes(ident));points=0;ch=[]
   for start,end in f['chunkSpans']:
    pcount=struct.unpack_from('<I',raw,start+width)[0];part=raw[start:end];assert pcount>0;points+=pcount;table.append((pcount,len(part)));pieces.append(part);ch.append(sha(part))
   assert points==len(h.points) and sum(len(x) for x in pieces[-len(ch):])==t-off-8
   bounds=struct.unpack_from('<6d',raw,179);returns=struct.unpack_from('<15Q',raw,255)
   assert all(math.isfinite(x) for x in bounds) and all(bounds[j]>=bounds[j+1] for j in (0,2,4))
   inputs.append(dict(file=f['file'],wireSHA=f['wireSHA'],points=points,chunkSHA=ch,bounds=bounds,returns=returns))
  assert len(set(prefixes))==1
  # Keep first exact original source metadata except declared aggregate fields.
  raw=(root/fs[0]['file']).read_bytes();off=struct.unpack_from('<I',raw,96)[0];prefix=bytearray(raw[:off+8]);pos=375
  for _ in range(struct.unpack_from('<I',raw,100)[0]):
   ln=struct.unpack_from('<H',raw,pos+20)[0]
   if raw[pos+2:pos+18].rstrip(b'\0')==b'laszip encoded':struct.pack_into('<I',prefix,pos+54+12,0xffffffff)
   pos+=54+ln
  bounds=[(max if j%2==0 else min)(x['bounds'][j] for x in inputs) for j in range(6)]
  returns=[sum(x['returns'][j] for x in inputs) for j in range(15)]
  total=sum(x['points'] for x in inputs);struct.pack_into('<6d',prefix,179,*bounds);struct.pack_into('<Q',prefix,247,total);struct.pack_into('<15Q',prefix,255,*returns);struct.pack_into('<q',prefix,off,off+8+sum(len(x) for x in pieces))
  tail,_=encode(table,True);oracle=io.BytesIO();lazrs.write_chunk_table(oracle,table,lazrs.LazVlr.new_for_compression(fs[0]['format'],0,True));assert tail==oracle.getvalue()
  target=out/f'{i}-{name}.laz';target.write_bytes(prefix+b''.join(pieces)+tail);actual=laspy.read(target,laz_backend=laspy.LazBackend.Lazrs);data=np.concatenate(decoded)
  assert actual.points.array.tobytes()==data.tobytes() and actual.header.point_count==total
  assert np.array_equal(actual.header.number_of_points_by_return,returns)
  xyz=np.stack((actual.x,actual.y,actual.z),axis=-1);assert np.array_equal(actual.header.maxs,xyz.max(axis=0)) and np.array_equal(actual.header.mins,xyz.min(axis=0))
  # Ordinary fresh re-encode of exactly the same ordered output is a control,
  # not expected to preserve original compressed chunks.
  h=actual.header.copy();ordinary=laspy.LasData(h,laspy.ScaleAwarePointRecord(data,actual.point_format,h.scales,h.offsets));fresh=out/f'{i}-{name}-fresh.laz';ordinary.write(fresh,laz_backend=laspy.LazBackend.Lazrs);assert laspy.read(fresh).points.array.tobytes()==data.tobytes()
  rows.append(dict(source=source,mode=name,inputs=inputs,output=target.name,outputSHA=sha(target.read_bytes()),bytes=target.stat().st_size,points=total,chunks=len(table),preservedChunkBytes=sum(len(x) for x in pieces),headerBytes=len(prefix),tableBytes=len(tail),rowsSHA=sha(data.tobytes()),freshBytes=fresh.stat().st_size,freshSHA=sha(fresh.read_bytes()),headerSHA=sha(prefix),tableSHA=sha(tail)))
print(json.dumps(rows,separators=(',',':')))
