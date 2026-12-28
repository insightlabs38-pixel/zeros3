import pathlib,sys,struct,zlib,zstandard,json,hashlib,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);schemas={x['name']:x['schema'] for x in json.load(open(sys.argv[2]))}
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));zd=zstandard.ZstdDecompressor()
def sha(b):return hashlib.sha256(b).hexdigest()
def tile(b,start,kind,generic=False):
 if generic:
  v,w,n,dt,cell,enc,ps=struct.unpack_from('<IQQBQB I',b,start);assert v==22 and enc==0 and ps==18
  end=start+34+ps+w;pos=start+34+ps
 else:pos=start;end=None;n=None
 count=struct.unpack_from('<Q',b,pos)[0];pos+=8;out=[]
 for i in range(count):
  orig,wire,meta=struct.unpack_from('<III',b,pos);pos+=12;m=b[pos:pos+meta];pos+=meta;d=b[pos:pos+wire];pos+=wire
  if kind=='none':
   assert meta==0 and wire==orig;out.append(d);continue
  nm,nd=struct.unpack_from('<II',m);assert nm==0 and len(m)==8+8*nd
  off=0;decoded=0
  for j in range(nd):
   a,c=struct.unpack_from('<II',m,8+8*j);v=zlib.decompress(d[off:off+c]) if kind=='gzip' else zd.decompress(d[off:off+c],max_output_size=a)
   assert len(v)==a;off+=c;decoded+=a;out.append(v)
  assert off==len(d) and decoded==orig
 if generic:assert pos==end and sum(map(len,out))==n
 return b''.join(out),pos

out=[]
for f in sorted((root/'__fragments').glob('*/__fragment_metadata.tdb')):
 b=f.read_bytes();n=struct.unpack_from('<Q',b,len(b)-8)[0];start=len(b)-8-n;version,size=struct.unpack_from('<IQ',b,start);assert version==22
 name=b[start+12:start+12+size].decode();schema=schemas[name];dims=schema['dimensions'];attrs=schema['attributes'];pos=start+12+size
 dense,empty=struct.unpack_from('<BB',b,pos);pos+=2;assert dense==0 and empty==0
 domains=[]
 for d in dims:
  assert d['type']==0
  domains.append(struct.unpack_from('<ii',b,pos));pos+=8
 tiles,last,ts,deleted=struct.unpack_from('<QQBB',b,pos);pos+=18;assert not ts and not deleted and 0<last<=schema['capacity']
 count=len(dims)+len(attrs)+1
 sizes=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count
 var_sizes=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count
 validity=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count
 rtree=struct.unpack_from('<Q',b,pos)[0];pos+=8
 offsets=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count
 rest=struct.unpack_from('<'+'Q'*(7*count+2),b,pos);pos+=8*(7*count+2);assert pos==len(b)-8
 assert sizes[len(attrs)]==0
 columns=[]
 for i,(field,filename,typ) in enumerate([(attrs[0],'a0.tdb','<i2'),(dims[0],'d0.tdb','<i4'),(dims[1],'d1.tdb','<i4')]):
  idx=i if i==0 else i+1
  d=(f.parent/filename).read_bytes();assert len(d)==sizes[idx] and var_sizes[idx]==0 and validity[idx]==0
  table,end=tile(b,offsets[idx],'gzip',True);k=struct.unpack_from('<Q',table)[0];starts=struct.unpack_from('<'+'Q'*k,table,8);assert k==tiles and len(table)==8+8*k and starts[0]==0
  ends=list(starts[1:])+[len(d)];segments=[]
  for t,(start,end) in enumerate(zip(starts,ends)):
   # Empty dimension pipeline inherits the array coordinate filter in core v22.
   filters=field['filters']['filters'] or (schema['coords']['filters'] if i else [])
   kind='none' if not filters else 'zstd'
   raw,actual_end=tile(d,start,kind);assert actual_end==end
   cells=last if t+1==tiles else schema['capacity'];v=np.frombuffer(raw,dtype=typ);assert len(v)==cells
   segments.append(dict(range=[start,end],decoded_sha=sha(raw),values=v))
  columns.append(segments)
 tree,end=tile(b,rtree,'gzip',True);fanout,levels=struct.unpack_from('<II',tree);q=8;bounds=[]
 for _ in range(levels):
  n=struct.unpack_from('<Q',tree,q)[0];q+=8;level=[]
  for j in range(n):level.append(struct.unpack_from('<iiii',tree,q));q+=16
  bounds.append(level)
 assert q==len(tree) and len(bounds[-1])==tiles
 for i in range(len(bounds)-1):
  parent,child=bounds[i],bounds[i+1]
  assert len(parent)==(len(child)+fanout-1)//fanout
  for j,mbr in enumerate(parent):
   batch=child[j*fanout:(j+1)*fanout];expected=(min(v[0] for v in batch),max(v[1] for v in batch),min(v[2] for v in batch),max(v[3] for v in batch))
   assert mbr==expected
 timestamp=int(f.parent.name.split('_')[2])
 with tiledb.open(str(root),'r',timestamp=timestamp,ctx=ctx) as a:d=a[:]
 oracle={(int(x),int(y)):int(v) for x,y,v in zip(d['x'],d['y'],d['v'])}
 seen=set();rows=[];coords=[]
 for i in range(tiles):
  va,x,y=[c[i] for c in columns]
  for xx,yy,vv in zip(x["values"],y["values"],va["values"]):
   coord=(int(xx),int(yy));assert coord not in seen and oracle[coord]==int(vv);seen.add(coord)
  actual=(int(np.min(x['values'])),int(np.max(x['values'])),int(np.min(y['values'])),int(np.max(y['values'])))
  assert actual==bounds[-1][i]
  coords.append((x['values'],y['values']))
  rows.append(dict(tile=i,cells=len(va['values']),columns={k:dict(byte_range=v['range'],decoded_sha=v['decoded_sha']) for k,v in zip(('a0','d0','d1'),(va,x,y))}))
 queries=[]
 for xl,xh,yl,yh in [(0,63,0,31),(100,130,40,50),(300,395,0,127),(800,834,100,127),(0,834,0,127)]:
  candidates=[i for i,(a,b,c,d) in enumerate(bounds[-1]) if a<=xh and b>=xl and c<=yh and d>=yl]
  actual=[i for i,(x,y) in enumerate(coords) if np.any((x>=xl)&(x<=xh)&(y>=yl)&(y<=yh))]
  assert set(actual)<=set(candidates)
  queries.append(dict(rect=[xl,xh,yl,yh],candidates=candidates,actual=actual))
 out.append(dict(fragment=f.parent.name,schema=name,tiles=rows,coords=len(seen),metadata_bytes=len(b),footer=n,fanout=fanout,levels=bounds,queries=queries))
print(json.dumps(out,indent=2))
