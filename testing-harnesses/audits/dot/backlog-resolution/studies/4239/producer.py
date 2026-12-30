import datetime,hashlib,io,json,pathlib,struct,sys
import laspy,lazrs,numpy as np
root,out=map(pathlib.Path,sys.argv[1:3]);out.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
prior={x['file']:x['sourceSHA'] for x in json.loads(pathlib.Path('studies/4215/out/result.json').read_text())['rows']}
sources=['pdal/lone-star.copc.laz','pdal/autzen_trim_7.las','laspy/append-bug.laz','laspy/fullwave.laz']
def layout(raw):
 off=struct.unpack_from('<I',raw,96)[0];size=struct.unpack_from('<H',raw,105)[0];fmt=raw[104]&63
 pos=struct.unpack_from('<H',raw,94)[0];n=struct.unpack_from('<I',raw,100)[0];v=[]
 for i in range(n):
  z=struct.unpack_from('<H',raw,pos+20)[0]
  if raw[pos+2:pos+18].rstrip(b'\0')==b'laszip encoded':v.append(raw[pos+54:pos+54+z])
  pos+=54+z
 assert len(v)==1;v=v[0];assert struct.unpack_from('<H',v)[0]==3
 items=[struct.unpack_from('<HHH',v,34+i*6) for i in range(struct.unpack_from('<H',v,32)[0])]
 names=[]
 for t,w,ver in items:
  if t==10:names+=['core','Z','classification','flags','intensity','scan_angle','user_data','point_source_id','gps_time']
  elif t==11:names+=['rgb']
  elif t==12:names+=['rgb','nir']
  elif t==13:names+=['wavepacket']
  elif t==14:names+=[f'extra{i}' for i in range(w)]
  else:raise AssertionError(t)
 p=io.BytesIO(raw);p.seek(off);ch=lazrs.read_chunk_table(p,lazrs.LazVlr(v));end=struct.unpack_from('<q',raw,off)[0];pos=off+8
 chunks=[];pieces=[('prefix',0,pos)]
 for n,z in ch:
  pts,*sizes=struct.unpack_from('<'+'I'*(1+len(names)),raw,pos+size);data=pos+size+4+4*len(names);assert data+sum(sizes)==pos+z
  c=[('seed_and_lengths',pos,data)]
  for label,s in zip(names,sizes):
   if s:c.append((label,data,data+s))
   data+=s
  assert data==pos+z
  pieces+=c;chunks.append((pos,pos+z,c,pts));pos+=z
 assert pos==end
 pieces.append(('tail',end,len(raw)));assert b''.join(raw[a:b] for _,a,b in pieces)==raw
 return pieces,chunks
def cost(pieces,raw,known):
 uniq={sha(raw[a:b]):b-a for _,a,b in pieces if a<b};novel=sum(n for h,n in uniq.items() if h not in known)
 return dict(pieces=len(pieces),unique=len(uniq),novel=novel,descriptor=len(pieces)*48,novelPlusDescriptor=novel+len(pieces)*48),set(uniq)
rows=[]
for i,name in enumerate(sources):
 p=root/name;assert sha(p.read_bytes())==prior[name];src=laspy.read(p,laz_backend=laspy.LazBackend.Lazrs)
 src.points=src.points[:min(len(src.points),120000)]
 header=laspy.LasHeader(point_format=src.point_format,version='1.4');header.scales=src.header.scales;header.offsets=src.header.offsets;header.creation_date=datetime.date(2024,1,1)
 fields=set(src.point_format.dimension_names);known={k:set() for k in ('layer','chunk','fixed')};basePieces={}
 for variant in ('base','repeat','classification','intensity','Z','rgb','gps_time','append','drop-first'):
  if variant=='rgb' and 'red' not in fields:continue
  final=src.points.array.copy();idx=np.arange(17,len(final),257)
  if variant=='classification':final['classification'][idx]^=np.uint8(1)
  elif variant=='intensity':final['intensity'][idx]^=np.uint16(1)
  elif variant=='Z':final['Z'][idx]+=np.int32(1)
  elif variant=='rgb':final['red'][idx]^=np.uint16(1)
  elif variant=='gps_time':final['gps_time'][idx]+=0.001
  elif variant=='append':final=np.concatenate([final,final[-min(len(final),2048):]])
  elif variant=='drop-first':final=final[1:].copy()
  d=laspy.LasData(header.copy(),laspy.ScaleAwarePointRecord(final,src.point_format,header.scales,header.offsets))
  dest=out/f'{i}-{variant}.laz';d.write(dest,laz_backend=laspy.LazBackend.Lazrs);raw=dest.read_bytes()
  assert laspy.read(dest,laz_backend=laspy.LazBackend.Lazrs).points.array.tobytes()==final.tobytes()
  pieces,chunks=layout(raw)
  cp=[pieces[0]]+[('chunk',a,b) for a,b,_,_ in chunks]+[pieces[-1]]
  fixed=[('fixed',a,min(a+65536,len(raw))) for a in range(0,len(raw),65536)]
  assert b''.join(raw[a:b] for _,a,b in cp)==raw
  panel={};baseOnly={}
  for m,spans in [('layer',pieces),('chunk',cp),('fixed',fixed)]:
   panel[m],digests=cost(spans,raw,known[m]);known[m]|=digests
   if variant=='base':basePieces[m]=digests
   baseOnly[m],_=cost(spans,raw,basePieces[m])
  per={}
  for label,a,b in pieces:
   h=sha(raw[a:b]);q=per.setdefault(label,dict(bytes=0,pieces=0,newVersusBaseBytes=0));q['bytes']+=b-a;q['pieces']+=1
   if h not in basePieces['layer']:q['newVersusBaseBytes']+=b-a
  rows.append(dict(source=name,sourceSHA=prior[name],file=dest.name,variant=variant,format=src.point_format.id,points=len(final),rawSHA=sha(final.tobytes()),wireSHA=sha(raw),wireBytes=len(raw),chunks=len(chunks),chunkSpans=[[a,b] for a,b,_,_ in chunks],layerSpans=[[label,a,b,sha(raw[a:b])] for label,a,b in pieces],history=panel,baseOnly=baseOnly,layerStats=per))
print(json.dumps(rows,separators=(',',':')))
