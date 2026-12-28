from osgeo import gdal
import sys,pathlib,json,math,random,hashlib
gdal.UseExceptions();root=pathlib.Path(sys.argv[1]);rng=random.Random(3106);out=[]
# Clip polygon against axis-aligned half planes. A nonzero contained polygon
# means the *area* of a pixel footprint overlaps the requested model rectangle.
def clip(poly,axis,v,sgn):
 if not poly:return []
 new=[];a=poly[-1];fa=sgn*(a[axis]-v)
 for b in poly:
  fb=sgn*(b[axis]-v)
  if (fa>=0)!=(fb>=0):
   r=fa/(fa-fb);new.append((a[0]+r*(b[0]-a[0]),a[1]+r*(b[1]-a[1])))
  if fb>=0:new.append(b)
  a,fa=b,fb
 return new
def overlap(poly,rect):
 for axis,v,s in [(0,rect[0],1),(0,rect[2],-1),(1,rect[1],1),(1,rect[3],-1)]:poly=clip(poly,axis,v,s)
 if len(poly)<3:return False
 # translate before shoelace to avoid huge coordinate cancellation.
 a=poly[0];q=[(p[0]-a[0],p[1]-a[1]) for p in poly]
 return abs(sum(x[0]*y[1]-x[1]*y[0] for x,y in zip(q,q[1:]+q[:1])))>1e-12
def apply(g,x,y):return (g[0]+g[1]*x+g[2]*y,g[3]+g[4]*x+g[5]*y)
for r in json.load(open('studies/3092/out/result.json')):
 if r['transform'] is None:continue
 f=root/r['file'];assert hashlib.sha256(f.read_bytes()).hexdigest()==r['wire_sha'];d=gdal.Open(str(f));w,h=d.RasterXSize,d.RasterYSize;gt=d.GetGeoTransform();inv=gdal.InvGeoTransform(gt);assert inv
 # Native prospective formula for 2-D inverse. Input is in declared TIFF model
 # coordinates, not arbitrary external CRS or geographic antimeridian.
 a,b,c,e=gt[1],gt[2],gt[4],gt[5];det=a*e-b*c;assert det
 def native(x,y):
  x-=gt[0];y-=gt[3];return ((e*x-b*y)/det,(-c*x+a*y)/det)
 corners=[apply(gt,x,y) for x,y in [(0,0),(w,0),(0,h),(w,h)]];mn=[min(q[i] for q in corners) for i in [0,1]];mx=[max(q[i] for q in corners) for i in [0,1]]
 pixels=[(x,y,[apply(gt,x,y),apply(gt,x+1,y),apply(gt,x+1,y+1),apply(gt,x,y+1)]) for y in range(h) for x in range(w)]
 results=[]
 for _ in range(40):
  x1,x2=sorted(rng.uniform(mn[0]-(mx[0]-mn[0])*.2,mx[0]+(mx[0]-mn[0])*.2) for _ in range(2));y1,y2=sorted(rng.uniform(mn[1]-(mx[1]-mn[1])*.2,mx[1]+(mx[1]-mn[1])*.2) for _ in range(2));rect=[x1,y1,x2,y2];p=[native(x,y) for x,y in [(x1,y1),(x1,y2),(x2,y1),(x2,y2)]]
  for q,(x,y) in zip(p,[(x1,y1),(x1,y2),(x2,y1),(x2,y2)]):
   z=apply(inv,x,y);assert max(abs(z[i]-q[i]) for i in [0,1])<1e-7
  lo=[max(0,min(w if i==0 else h,math.floor(min(q[i] for q in p)))) for i in [0,1]]
  hi=[max(0,min(w if i==0 else h,math.ceil(max(q[i] for q in p)))) for i in [0,1]]
  exact={(x,y) for x,y,poly in pixels if overlap(poly,rect)};candidate={(x,y) for y in range(lo[1],hi[1]) for x in range(lo[0],hi[0])};assert exact<=candidate
  if gt[2]==0 and gt[4]==0:assert exact==candidate
  results.append(dict(rect=rect,raster_window=lo+hi,true_pixels=len(exact),candidate_pixels=len(candidate)))
 out.append(dict(file=r['file'],point=r['point'],rotated=bool(gt[2] or gt[4]),queries=results))
print(json.dumps(out,indent=2))
