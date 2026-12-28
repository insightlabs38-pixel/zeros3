import pathlib,sys,struct,json,hashlib
from osgeo import ogr
ogr.UseExceptions();p=pathlib.Path(sys.argv[1]);b=p.read_bytes();at=0;out=[]
while at<len(b):
 i,n=struct.unpack_from('<ii',b,at);at+=8;assert i==len(out)
 if n==-1:out.append(dict(id=i,kind=None,box=None,wkb_sha=None));continue
 assert n>=5 and at+n<=len(b);data=b[at:at+n];at+=n;g=ogr.CreateGeometryFromWkb(data);assert g is not None;kind=g.GetGeometryType();assert kind in (1,2,3);box=None
 if not g.IsEmpty():
  a,c,b1,d=g.GetEnvelope();box=[a,b1,c,d]
 out.append(dict(id=i,kind=kind,box=box,wkb_sha=hashlib.sha256(data).hexdigest()))
assert at==len(b) and len(out)==8192
print(json.dumps(out,separators=(',',':')))
