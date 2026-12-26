import pathlib,struct,zlib,json,hashlib
from pyroaring import BitMap64
d=pathlib.Path(__file__).parent/"data"
rows=json.loads((d/"manifest.json").read_text());by={r["Path"]:r for r in rows}
def bitmap(r):
 b=BitMap64()
 for a,z in r["Ranges"]:b.add_range(a,z)
 return b
def decode(b):
 n=struct.unpack_from(">I",b)[0]
 assert n==len(b)-8 and b[4:8]==b"\xd1\xd3\x39\x64"
 assert zlib.crc32(b[4:-4])==struct.unpack_from(">I",b,len(b)-4)[0]
 return BitMap64.deserialize(b[8:-4])
def verify_puffin(p):
 b=p.read_bytes();assert b[:4]==b[-4:]==b"PFA1" and b[-8:-4]==b"\0"*4
 n=struct.unpack_from("<I",b,len(b)-12)[0];at=len(b)-12-n
 assert b[at-4:at]==b"PFA1"
 foot=json.loads(b[at:at+n]);off=4
 for x in foot["blobs"]:
  assert x["offset"]==off and x["type"]=="deletion-vector-v1" and x["fields"]==[2147483645] and x["snapshot-id"]==x["sequence-number"]==-1 and "compression-codec" not in x
  r=by[x["properties"]["referenced-data-file"]];end=off+x["length"];bm=decode(b[off:end])
  assert bm==bitmap(r) and int(x["properties"]["cardinality"])==len(bm)==r["Count"]
  off=end
 assert off==at-4
 return len(foot["blobs"])
for r in rows:
 b=(d/(r["Name"]+".native.dv")).read_bytes();assert decode(b)==bitmap(r)
 p=d/(r["Name"]+".native.puffin");assert verify_puffin(p)==1
 print(r["Name"],r["Count"],len(b),p.stat().st_size,hashlib.sha256(b).hexdigest(),"independent exact")
p=d/"actual-multi.native.puffin";n=verify_puffin(p);assert n==3
print("multiple exact independent blob references",n,"Puffin bytes",p.stat().st_size)
