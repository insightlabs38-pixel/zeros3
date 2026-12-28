import json,struct,hashlib
from osgeo import ogr
ogr.UseExceptions()
wkt=[
'MULTIPOINT ((1 2),(3 4))',
'MULTILINESTRING ((-3 0,2 4),(5 1,8 -2))',
'MULTIPOLYGON (((0 0,2 0,2 2,0 0)),((4 4,7 4,7 7,4 4)))',
'GEOMETRYCOLLECTION (POINT (0 9),LINESTRING (2 0,3 4),POLYGON ((-2 -2,0 -2,0 0,-2 -2)))',
'GEOMETRYCOLLECTION (MULTIPOINT ((-5 4),(1 2)),GEOMETRYCOLLECTION (LINESTRING (0 0,5 1),POINT (7 -9)))',
'MULTIPOINT EMPTY','MULTILINESTRING EMPTY','MULTIPOLYGON EMPTY','GEOMETRYCOLLECTION EMPTY',
'GEOMETRYCOLLECTION Z (POINT Z (0 1 2),LINESTRING Z (3 4 5,6 7 -1))',
'MULTIPOINT M ((1 2 13),(3 4 20))',
'MULTIPOLYGON ZM (((0 0 1 2,2 0 3 4,2 2 5 6,0 0 1 2)))'
]
rows=[]
for i,z in enumerate(wkt):
 g=ogr.CreateGeometryFromWkt(z);assert g is not None;raw=bytes(g.ExportToIsoWkb(ogr.wkbNDR if i%2 else ogr.wkbXDR));h=ogr.CreateGeometryFromWkb(raw);assert h is not None
 code=struct.unpack_from(('<' if raw[0] else '>')+'I',raw,1)[0];box=None
 if not h.IsEmpty():a,b,c,d=h.GetEnvelope();box=[a,c,b,d]
 rows.append(dict(wkt=z,wkb=raw.hex(),sha=hashlib.sha256(raw).hexdigest(),code=code,empty=bool(h.IsEmpty()),planar_bbox=box,has_z=bool(h.Is3D()),has_m=bool(h.IsMeasured())))
print(json.dumps(rows,indent=2))
