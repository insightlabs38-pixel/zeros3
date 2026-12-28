import pathlib,sys,json,struct,zstandard,zlib,numpy as np,hashlib,itertools,statistics
source=pathlib.Path('studies/3011/var-nullable-map.py').read_text();exec(source.split('def parse(root,oracle,capacity):')[0])
base=pathlib.Path(sys.argv[1]);ordinary=json.load(open('studies/2996/out/result.json'));rtree=json.load(open('studies/2998/out/result.json'));deleted=json.load(open('studies/3005/out/result.json'));rt={r['fragment']:r['levels'] for r in rtree};out=[]
rectangles=[(0,63,0,31),(100,130,40,50),(300,395,0,127),(800,834,100,127),(0,834,0,127),(500,620,15,45)]
bands=[(0,32767),(24000,25500),(27000,28000),(30000,32767),(32700,32767)]
for root,records,history in [(base/'zs-tiledb-history2918/sparse',ordinary,False),(base/'zs-tiledb-deletecon3003',deleted,True)]:
 for r in records:
  p=root/'__fragments'/r['fragment'];b=(p/'__fragment_metadata.tdb').read_bytes();foot=u64(b,len(b)-8);pos=len(b)-8-foot;ver,sz=struct.unpack_from('<IQ',b,pos);pos+=12+sz+2+16;nt,last,ts,dl=struct.unpack_from('<QQBB',b,pos);pos+=18;fields=4+ts+2*dl;pos+=fields*24;rtOff=u64(b,pos);pos+=8;tabs=[struct.unpack_from('<'+'Q'*fields,b,pos+i*fields*8) for i in range(8)];assert nt==len(r['tiles']);m1,e1=tile(b,tabs[4][0],'gzip',True);m2,e2=tile(b,tabs[5][0],'gzip',True);tree,te=tile(b,rtOff,'gzip',True);assert struct.unpack_from('<QQ',m1)==(nt*2,0) and struct.unpack_from('<QQ',m2)==(nt*2,0);mins=struct.unpack_from('<'+'h'*nt,m1,16);maxs=struct.unpack_from('<'+'h'*nt,m2,16);bounds=(r['levels'] if history else rt[r['fragment']])[-1];assert len(bounds)==nt
  metadata_wire=(e1-tabs[4][0])+(e2-tabs[5][0]);rtree_wire=te-rtOff;tiles=[];wire=[]
  for i,t in enumerate(r['tiles']):
   data={};cost=0
   for name,dtype in [('a0','<i2'),('d0','<i4'),('d1','<i4')]:
    c=t['columns'][name];a,z=c['byte_range'];f=(p/(name+'.tdb')).read_bytes();raw,end=tile(f,a,'zstd');assert end==z and sha(raw)==c['decoded_sha'];data[name]=np.frombuffer(raw,dtype=dtype);cost+=z-a
   v,x,y=data['a0'],data['d0'],data['d1'];assert (int(v.min()),int(v.max()))==(mins[i],maxs[i]);assert (int(x.min()),int(x.max()),int(y.min()),int(y.max()))==tuple(bounds[i]);tiles.append((v,x,y));wire.append(cost)
  rows=[]
  for (xl,xh,yl,yh),(vl,vh) in itertools.product(rectangles,bands):
   rb=[i for i,(a,z,c,d) in enumerate(bounds) if z>=xl and a<=xh and d>=yl and c<=yh];ab=[i for i,(a,z) in enumerate(zip(mins,maxs)) if z>=vl and a<=vh];both=sorted(set(rb)&set(ab));actual=[];matches=0
   for i,(v,x,y) in enumerate(tiles):
    n=int(np.sum((x>=xl)&(x<=xh)&(y>=yl)&(y<=yh)&(v>=vl)&(v<=vh)))
    if n:actual.append(i);matches+=n
   assert set(actual)<=set(both);rows.append(dict(rect=[xl,xh,yl,yh],value_band=[vl,vh],rtree=rb,stats=ab,both=both,actual=actual,matches=matches,rtree_wire=sum(wire[i] for i in rb),both_wire=sum(wire[i] for i in both),whole_wire=sum(wire)))
  out.append(dict(root=str(root),fragment=r['fragment'],physical_versions=history,tiles=nt,stats_wire=metadata_wire,rtree_wire=rtree_wire,queries=rows))
print(json.dumps(out,indent=2))
