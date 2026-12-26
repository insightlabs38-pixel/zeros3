import json,pathlib,sys
p=pathlib.Path(sys.argv[1])
count=0
for line in p.read_text().splitlines():
 r=json.loads(line)
 if r.get("unsupported"): continue
 root=pathlib.Path("/tmp/zs-resume/studies/1872/data" if r["File"].endswith(".safetensors") else "/tmp/zs-resume/studies/1860/data")
 if r["dtype"] not in ("F32","F16"): continue
 with (root/r["File"]).open("rb") as f:
  f.seek(r["offset"]);b=f.read(r["bytes"])
 frac,exp,width=(23,8,4) if r["dtype"]=="F32" else (10,5,2)
 total=nan=pos=neg=0
 for i in range(0,len(b),width):
  k=int.from_bytes(b[i:i+width],"little");e=(k>>frac)&((1<<exp)-1);m=k&((1<<frac)-1)
  if e==(1<<exp)-1:
   if m: nan+=1
   elif k>>(width*8-1): neg+=1
   else: pos+=1
  else:
   if e:m|=1<<frac
   total+=m*m<<(2*max(e-1,0))
 assert len(b)//width==r["count"] and int(r["finite_norm_squared_units_hex"],16)==total
 assert (nan,pos,neg)==(r["nan_count"],r["positive_infinity_count"],r["negative_infinity_count"])
 assert r["norm_unit_exponent"]==(-298 if width==4 else -48)
 count+=1
 print(r["File"],r["name"],r["count"],"exact")
assert count>0
print("independent additional physical F32/F16 tensors verified",count)
