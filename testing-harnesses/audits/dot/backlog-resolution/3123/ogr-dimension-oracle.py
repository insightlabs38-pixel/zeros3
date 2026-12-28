import pathlib,sys,json,struct,math
from osgeo import ogr
ogr.UseExceptions();p=pathlib.Path(sys.argv[1]);b=p.read_bytes();at=0;groups=[]
want=json.load(open('studies/3122/out/result.json'))['groups']
for gi in range(8):
 vals=[[] for _ in range(4)];typ=set();null=empty=0
 for k in range(32):
  i,n=struct.unpack_from('<ii',b,at);at+=8;assert i==gi*32+k
  if n==-1:null+=1;continue
  data=b[at:at+n];at+=n;g=ogr.CreateGeometryFromWkb(data);assert g is not None
  code=struct.unpack_from(('<' if data[0] else '>')+'I',data,1)[0];typ.add(code)
  if g.IsEmpty():empty+=1;continue
  assert g.GetGeometryName()=='POINT'
  vals[0].append(g.GetX());vals[1].append(g.GetY())
  if g.Is3D():vals[2].append(g.GetZ())
  if g.IsMeasured():vals[3].append(g.GetM())
 w=want[gi]['geo'];assert w is not None
 actual={}
 for name,v in zip('xyzm',vals):
  actual[name+'min']=min(v) if v else None;actual[name+'max']=max(v) if v else None
 assert actual=={k:v for k,v in w.items() if k!='geospatial_types'},(gi,actual,w)
 assert set(w['geospatial_types'] or [])==typ
 groups.append(dict(group=gi,types=sorted(typ),bounds=actual,null=null,empty=empty))
assert at==len(b)
print(json.dumps(groups,indent=2))
