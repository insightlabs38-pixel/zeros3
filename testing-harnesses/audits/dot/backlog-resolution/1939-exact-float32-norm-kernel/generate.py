import pathlib,sys,json,hashlib,math
import numpy as np,zarr
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True,parents=True);rows=[]
names=["t5-zstd-base","t5-zstd-edit","t5-shard-edit","bert-gzip-big","llama-raw","bert-shard-control"]
with (out/"vectors.bin").open("wb") as f:
 for name in names:
  a=np.asarray(zarr.open_array(str(src/name))[:]);endian="big" if name=="bert-gzip-big" else "little"
  for idx,start in enumerate(range(0,len(a),256)):
   x=a[start:start+256];v=x.astype(">f4" if endian=="big" else "<f4",copy=False).tobytes();off=f.tell();f.write(v)
   # Independent rational expansion: Python double conversion exact for binary32,
   # no decoding of mantissa/exponent bit layout used by Go candidate.
   total=nan=inf=0
   for y in x.ravel():
    q=float(y)
    if math.isnan(q):nan+=1;continue
    if math.isinf(q):inf+=1;continue
    n,d=q.as_integer_ratio();shift=298-2*(d.bit_length()-1);assert shift>=0;total+=(n*n)<<shift
   rows.append(dict(group=name,index=idx,offset=off,bytes=len(v),sha256=hashlib.sha256(v).hexdigest(),endian=endian,acc=hex(total)[2:],nan=nan,inf=inf,count=x.size))
 # Controlled extreme and signed zeros, full exact dyadic range.
 x=np.array([0x00000001,0x007fffff,0x00800000,0x7f7fffff,0xff7fffff,0x80000000,0,0x7fc00000,0x7f800000,0xff800000],dtype="<u4").view("<f4");v=x.tobytes();off=f.tell();f.write(v);total=nan=inf=0
 for y in x:
  q=float(y)
  if math.isnan(q):nan+=1;continue
  if math.isinf(q):inf+=1;continue
  n,d=q.as_integer_ratio();total+=(n*n)<<(298-2*(d.bit_length()-1))
 rows.append(dict(group="extremes",index=0,offset=off,bytes=len(v),sha256=hashlib.sha256(v).hexdigest(),endian="little",acc=hex(total)[2:],nan=nan,inf=inf,count=x.size))
(out/"manifest.json").write_text(json.dumps(rows,indent=2)+"\n")
print("actual producer chunks + control",len(rows),"bytes",(out/"vectors.bin").stat().st_size)
