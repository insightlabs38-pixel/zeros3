import pathlib,sys,json,hashlib,struct,math
from osgeo import gdal
sys.path.insert(0,'studies/3064');from ifd import parse
out=[]
for root in map(pathlib.Path,sys.argv[1:]):
 for p in sorted(root.glob('*.tif')):
  b=p.read_bytes();o,big,h,ds=parse(b);d=ds[0];t=d['tags'];gdal.SetConfigOption('GTIFF_POINT_GEO_IGNORE','FALSE');g=gdal.Open(str(p));expected=g.GetGeoTransform(can_return_null=True);crs=g.GetSpatialRef();expected_epsg=int(crs.GetAuthorityCode(None)) if crs and crs.GetAuthorityCode(None) else None
  def raw(id,typ):
   x=t.get(id)
   if x is None:return None
   assert x['type']==typ
   return b[x['offset']:x['offset']+x['length']]
  def values(id,typ,fmt):
   q=raw(id,typ);return None if q is None else list(struct.unpack(o+fmt*t[id]['count'],q))
  k=values(34735,3,'H');dbl=values(34736,12,'d');asc=raw(34737,2);scale=values(33550,12,'d');tie=values(33922,12,'d');matrix=values(34264,12,'d')
  if k is None:
   assert expected is None and expected_epsg is None
   out.append(dict(root=root.name,file=p.name,sha=hashlib.sha256(b).hexdigest(),keys=[],transform=None,epsg=None));continue
  assert k[:3] in ([1,1,0],[1,1,1]) and len(k)>=4+4*k[3]
  keys=[];seen=set()
  for n in range(k[3]):
   key,loc,count,off=k[4+4*n:8+4*n];assert key not in seen and count>0;seen.add(key)
   if loc==0:assert count==1;v=[off]
   elif loc==34735:assert off+count<=len(k);v=k[off:off+count]
   elif loc==34736:assert dbl is not None and off+count<=len(dbl);v=dbl[off:off+count]
   elif loc==34737:assert asc is not None and off+count<=len(asc);v=asc[off:off+count].hex()
   else:raise ValueError(loc)
   keys.append(dict(id=key,location=loc,count=count,offset=off,value=v))
  m={r['id']:r['value'] for r in keys};assert m[1024] in ([1],[2]) and m[1025] in ([1],[2]);point=m[1025]==[2];epsg=m[3072 if m[1024]==[1] else 2048][0];assert epsg==expected_epsg
  if matrix is not None:
   assert scale is None and tie is None and len(matrix)==16 and matrix[12:]==[0,0,0,1];gt=[matrix[3],matrix[0],matrix[1],matrix[7],matrix[4],matrix[5]]
  else:
   assert len(scale)==3 and len(tie)==6;gt=[tie[3]-tie[0]*scale[0],scale[0],0,tie[4]+tie[1]*scale[1],0,-scale[1]]
  physical=gt.copy()
  if point:gt[0]-=(gt[1]+gt[2])/2;gt[3]-=(gt[4]+gt[5])/2
  assert all(math.isclose(a,b,rel_tol=0,abs_tol=1e-9) for a,b in zip(gt,expected)),(p,gt,expected)
  out.append(dict(root=root.name,file=p.name,sha=hashlib.sha256(b).hexdigest(),keys=keys,version=k[:3],scale=scale,tie=tie,matrix=matrix,point=point,raw_affine=physical,transform=gt,epsg=epsg))
print(json.dumps(out,indent=2,allow_nan=False))
