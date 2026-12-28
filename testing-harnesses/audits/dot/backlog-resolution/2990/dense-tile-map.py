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
 b=f.read_bytes();n=struct.unpack_from('<Q',b,len(b)-8)[0];start=len(b)-8-n;v,size=struct.unpack_from('<IQ',b,start);assert v==22
 name=b[start+12:start+12+size].decode();schema=schemas[name];dims=schema['dimensions'];attrs=schema['attributes'];pos=start+12+size
 dense,empty=struct.unpack_from('<BB',b,pos);pos+=2;assert dense==1 and empty==0
 domains=[]
 for d in dims:
  assert d['type']==0
  domains.append(struct.unpack_from('<ii',b,pos));pos+=8
 sparse_tiles,last,ts,deleted=struct.unpack_from('<QQBB',b,pos);pos+=18;assert not ts and not deleted
 count=len(dims)+len(attrs)+1
 sizes=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count;var_sizes=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count;validity=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count
 rtree=struct.unpack_from('<Q',b,pos)[0];pos+=8
 offsets=struct.unpack_from('<'+'Q'*count,b,pos);pos+=8*count
 # All other 7 arrays and two aggregate offsets are bounded footer bytes even when unused here.
 rest=struct.unpack_from('<'+'Q'*(7*count+2),b,pos);pos+=8*(7*count+2);assert pos==len(b)-8
 x0,x1=domains[0];y0,y1=domains[1];xt=struct.unpack('<i',bytes.fromhex(dims[0]['tile_extent']))[0];yt=struct.unpack('<i',bytes.fromhex(dims[1]['tile_extent']))[0]
 grid=[(x,y) for x in range(x0//xt,x1//xt+1) for y in range(y0//yt,y1//yt+1)]
 t=int(f.parent.name.split('_')[2]);rows=[]
 with tiledb.open(str(root),'r',timestamp=t,ctx=ctx) as a:official=a[:]
 for i,attr in enumerate(attrs):
  if attr['type']!=7:raise RuntimeError('fixture type differs')
  source=f.parent/f'a{i}.tdb';d=source.read_bytes();assert len(d)==sizes[i] and var_sizes[i]==0 and validity[i]==0
  table,end=tile(b,offsets[i],'gzip',True);k=struct.unpack_from('<Q',table)[0];starts=struct.unpack_from('<'+'Q'*k,table,8);assert len(table)==8+8*k and k==len(grid) and starts[0]==0
  ends=list(starts[1:])+[len(d)]
  for (x,y),start,end in zip(grid,starts,ends):
   kind='none' if not attr['filters']['filters'] else 'zstd';raw,actual_end=tile(d,start,kind);assert actual_end==end and len(raw)==xt*yt*2
   v=np.frombuffer(raw,dtype='<i2').reshape(xt,yt)
   lo=max(x*xt,x0);hi=min((x+1)*xt-1,x1);ly=max(y*yt,y0);hy=min((y+1)*yt-1,y1)
   assert np.array_equal(v[lo-x*xt:hi-x*xt+1,ly-y*yt:hy-y*yt+1],official[attr['name']][lo:hi+1,ly:hy+1])
   rows.append(dict(attr=attr['name'],tile=[x,y],byte_range=[start,end],decoded_sha=sha(raw),visible_cells=(hi-lo+1)*(hy-ly+1)))
 out.append(dict(fragment=f.parent.name,schema=name,domains=domains,metadata_bytes=len(b),footer=n,files=list(sizes),offset_table=offsets[:len(attrs)],tiles=rows))
print(json.dumps(out,indent=2))
