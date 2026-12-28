import hashlib,json,math
from osgeo import ogr
ogr.UseExceptions()
rows=[]
for x in json.load(open('studies/3140/out/result.json')):
 b=bytes.fromhex(x['wkb']);assert hashlib.sha256(b).hexdigest()==x['sha'];g=ogr.CreateGeometryFromWkb(b);values=[[] for _ in range(4)];nodes=0
 def visit(q):
  global nodes
  nodes+=1
  if q.GetGeometryCount():
   for i in range(q.GetGeometryCount()):visit(q.GetGeometryRef(i))
  elif not q.IsEmpty():
   for i in range(q.GetPointCount()):
    a=q.GetPointZM(i)
    for j in [0,1]+([2] if q.Is3D() else [])+([3] if q.IsMeasured() else []):
     if not math.isnan(a[j]):values[j].append(a[j])
 visit(g)
 lo=[min(x) if x else None for x in values];hi=[max(x) if x else None for x in values]
 if x['planar_bbox'] is not None:assert [lo[0],lo[1],hi[0],hi[1]]==x['planar_bbox']
 rows.append(dict(wkb=x['wkb'],sha=x['sha'],code=x['code'],lo=lo,hi=hi,ogr_nodes=nodes))
print(json.dumps(rows,indent=2))
