import hashlib,io,json,pathlib,struct,sys
import laspy,lazrs,numpy as np
roots=list(map(pathlib.Path,sys.argv[1:4]))
def sha(b):return hashlib.sha256(b).hexdigest()
files=[]
for x in json.loads(pathlib.Path('studies/4215/out/result.json').read_text())['rows']:
 if x.get('physical',{}).get('compressed'):files.append((0,x['file'],x['sourceSHA']))
for x in json.loads(pathlib.Path('studies/4216/out/result.json').read_text())['rows']:
 if x['compressed']:files.append((1,x['file'],x['wireSHA']))
files.append((2,'autzen-classified.copc.laz','db2d56cdfa058bffccdc5d6019dae2fc9c6a551df10a5523c06c76a3e25a27fa'))
out=[]
for root,name,expected in files:
 p=roots[root]/name;raw=p.read_bytes();assert sha(raw)==expected
 with laspy.open(p,laz_backend=laspy.LazBackend.Lazrs) as r:
  h=r.header;off=h.offset_to_point_data;points=h.point_count;width=h.point_format.size;fmt=h.point_format.id;end=h.start_of_first_evlr or len(raw)
  if not h.number_of_evlrs:end=len(raw)
  # The exact original LASzip VLR is parsed, not reserialized by laspy.
  pos=h.header_size if hasattr(h,'header_size') else int.from_bytes(raw[94:96],'little')
  vlist=[]
  for j in range(int.from_bytes(raw[100:104],'little')):
   ln=int.from_bytes(raw[pos+20:pos+22],'little')
   if raw[pos+2:pos+18].rstrip(b'\0')==b'laszip encoded' and int.from_bytes(raw[pos+18:pos+20],'little')==22204:vlist.append(raw[pos+54:pos+54+ln])
   assert pos+54+ln<=off;pos+=54+ln
  assert len(vlist)==1
  v=vlist[0];comp,coder,major,minor,rev,opts,chunk=struct.unpack_from('<HHBBHII',v);nitem=struct.unpack_from('<H',v,32)[0]
  assert len(v)==34+6*nitem and comp in (2,3) and coder==0
  items=[struct.unpack_from('<HHH',v,34+i*6) for i in range(nitem)];assert sum(x[1] for x in items)==width
  tab=struct.unpack_from('<q',raw,off)[0]
  if tab==-1:tab=struct.unpack_from('<q',raw,len(raw)-8)[0];end=min(end,len(raw)-8)
  assert off+8<=tab<=end-8
  version,count=struct.unpack_from('<II',raw,tab);assert version==0 and count<=100000 and count<=(tab-off-8)//max(width,1)
  f=io.BytesIO(raw);f.seek(off);table=lazrs.read_chunk_table(f,lazrs.LazVlr(v));assert len(table)==count and f.tell()==off+8
  f.seek(tab);tableOnly=lazrs.read_chunk_table_only(f,lazrs.LazVlr(v));assert len(tableOnly)==len(table) and all(a[1]==b[1] and (a[0]==b[0] or chunk not in (0,0xffffffff) and b[0] in (0,chunk)) for a,b in zip(table,tableOnly)),(name,table[:2],tableOnly[:2])
  layerNames=[]
  if comp==3:
   assert fmt>=6 and items[0]==(10,30,3) or comp==3 and fmt>=6 and items[0]==(10,30,4)
   for typ,size,ver in items:
    assert ver in (3,4)
    if typ==10:assert size==30;layerNames.extend(['core','Z','classification','flags','intensity','scan_angle','user_data','point_source_id','gps_time'])
    elif typ==11:assert size==6;layerNames.append('rgb')
    elif typ==12:assert size==8;layerNames.extend(['rgb','nir'])
    elif typ==13:assert size==29;layerNames.append('wavepacket')
    elif typ==14:layerNames.extend(f'extra{i}' for i in range(size))
    else:raise AssertionError(items)
  pos=off+8;ordinal=0;rows=[];fullLayerBytes=xyzLayerBytes=classLayerBytes=0
  for i,(nominal,byteSize) in enumerate(table):
   n=nominal if chunk in (0,0xffffffff) else min(nominal,points-ordinal)
   assert n>0 and byteSize>=width and pos+byteSize<=tab
   row=dict(offset=pos,bytes=byteSize,first=ordinal,points=n,compressedSHA=sha(raw[pos:pos+byteSize]),seedSHA=sha(raw[pos:pos+width]))
   if comp==3:
    dataoff=pos+width;actual=struct.unpack_from('<I',raw,dataoff)[0];assert actual==n,(name,i,actual,n)
    sizes=struct.unpack_from('<'+'I'*len(layerNames),raw,dataoff+4)
    cur=dataoff+4+4*len(sizes);assert cur+sum(sizes)==pos+byteSize,(name,i,sizes,byteSize)
    layers=[]
    for label,z in zip(layerNames,sizes):
     layers.append(dict(name=label,offset=cur,bytes=z,sha=sha(raw[cur:cur+z])));cur+=z
    row['layers']=layers;meta=width+4+4*len(sizes)
    fullLayerBytes+=byteSize;xyz=meta+sizes[0]+sizes[1];xyzLayerBytes+=xyz;classLayerBytes+=xyz+sizes[2]
   rows.append(row);pos+=byteSize;ordinal+=n
  assert pos==tab and ordinal==points
  # Independently ask the producer's public reader for actual point fields,
  # including randomly located chunk starts; compare the uncompressed seed.
  inds=sorted(set([0,count-1,count//2]+[int((count-1)*i/7) for i in range(8)])) if count else []
  selected=[]
  with laspy.open(p,laz_backend=laspy.LazBackend.Lazrs,decompression_selection=laspy.DecompressionSelection.XY_RETURNS_CHANNEL|laspy.DecompressionSelection.Z|laspy.DecompressionSelection.CLASSIFICATION) as partial:
   for i in inds:
    row=rows[i];r.seek(row['first']);n=min(17,row['points']);a=r.read_points(n);assert len(a)==n and sha(a.array[:1].tobytes())==row['seedSHA'],(name,i)
    if comp==3:
     partial.seek(row['first']);b=partial.read_points(n)
     for field in ('X','Y','Z','classification','return_number','number_of_returns','scanner_channel'):assert np.array_equal(np.asarray(a[field]),np.asarray(b[field])),(name,i,field)
    selected.append(dict(chunk=i,n=n,rawSHA=sha(a.array.tobytes()),xyzSHA=sha(np.stack((a.X,a.Y,a.Z),axis=-1).astype('<i4',copy=False).tobytes()),classSHA=sha(np.asarray(a.classification,dtype='u1').tobytes())))
  out.append(dict(source=name,root=root,sourceSHA=expected,size=len(raw),points=points,width=width,format=fmt,compressor=comp,coder=coder,version=[major,minor,rev],options=opts,nominalChunk=chunk,tableOffset=tab,chunkCount=count,items=items,layerNames=layerNames,fullLayerBytes=fullLayerBytes,xyzLayerBytes=xyzLayerBytes,classificationLayerBytes=classLayerBytes,rows=rows,selected=selected))
print(json.dumps(out,separators=(',',':')))
