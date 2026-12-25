from pathlib import Path
import hashlib,json,struct,sys
root=Path(sys.argv[1])
expected={"base":"80521b40281d6ce74e35c9282c22539e75aa0ac8578892b2a59955ef78d55da1","instruct":"5af571cbf074e6d21a03528d2330792e532ca608f24ac70a143f6b369968ab8c"}
keys=[f"model.layers.{layer}.{suffix}" for layer in (0,14,29) for suffix in ("input_layernorm.weight","self_attn.q_proj.weight","self_attn.k_proj.weight","mlp.down_proj.weight")]
keys.extend(["model.layers.14.mlp.gate_proj.weight","model.layers.14.mlp.up_proj.weight"])
for name,h in expected.items():
 p=root/(name+".safetensors")
 with p.open("rb") as f: assert hashlib.file_digest(f,"sha256").hexdigest()==h
 with p.open("rb") as f:
  n=struct.unpack("<Q",f.read(8))[0];header=json.loads(f.read(n));out_header={"__metadata__":{"format":"pt"}};parts=[];off=0
  for key in keys:
   t=header[key];assert t["dtype"]=="BF16"
   a,b=t["data_offsets"];f.seek(8+n+a);data=f.read(b-a);assert len(data)==b-a
   out_header[key]={"dtype":t["dtype"],"shape":t["shape"],"data_offsets":[off,off+len(data)]};off+=len(data);parts.append(data)
   print(name,key,t["shape"],a,b,hashlib.sha256(data).hexdigest())
  enc=json.dumps(out_header,separators=(",",":")).encode();enc+=b" "*((-len(enc))%8)
  target=root/(name+"-subset.safetensors")
  with target.open("wb") as o:
   o.write(struct.pack("<Q",len(enc)));o.write(enc)
   for data in parts:o.write(data)
  with target.open("rb") as o: digest=hashlib.file_digest(o,"sha256").hexdigest()
  print("subset",name,target.stat().st_size,digest,"source",h)
