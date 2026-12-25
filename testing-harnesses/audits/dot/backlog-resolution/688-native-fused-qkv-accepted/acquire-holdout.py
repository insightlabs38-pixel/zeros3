import json,struct,hashlib,urllib.request,sys,pathlib
out=pathlib.Path(sys.argv[1]);w=pathlib.Path(sys.argv[2]);header=(w/"qwen572-study/instruct.header.json").read_bytes();meta=json.loads(header);n=len(header)
revision="eaa56b503cc0a8a4d15de1dd8bd2a7e95a716be2";url=f"https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct/resolve/{revision}/model.safetensors"
keys=[f"model.layers.11.self_attn.{k}_proj.weight" for k in ["q","k","v"]]
b=pathlib.Path("/tmp/zs-qwen572/instruct-subset.safetensors").read_bytes();h=struct.unpack("<Q",b[:8])[0];sub=json.loads(b[8:8+h]);parts=[];dest={"__metadata__":{"format":"pt"}};receipt=[];pos=0
for k in keys:
 v=meta[k];a,z=v["data_offsets"];assert v["dtype"]=="BF16"
 if k in sub:
  lo,hi=sub[k]["data_offsets"];data=b[8+h+lo:8+h+hi];tag="reused prior complete acquired tensor"
 else:
  lo,hi=8+n+a,7+n+z;req=urllib.request.Request(url,headers={"Range":f"bytes={lo}-{hi}","Accept-Encoding":"identity"})
  with urllib.request.urlopen(req,timeout=30) as r:
   tag=r.headers.get("Content-Range","");assert r.status==206 and tag==f"bytes {lo}-{hi}/988097824";data=r.read(hi-lo+2);assert len(data)==hi-lo+1
 assert len(data)==z-a
 sha=hashlib.sha256(data).hexdigest();dest[k]={"dtype":v["dtype"],"shape":v["shape"],"data_offsets":[pos,pos+len(data)]};pos+=len(data);parts.append(data);receipt.append({"url":url,"revision":revision,"tensor":k,"shape":v["shape"],"source_offsets":[a,z],"range":tag,"sha256":sha});print(k,v["shape"],len(data),tag,sha,flush=True)
hh=json.dumps(dest,separators=(",",":")).encode();hh+=b" "*((-len(hh))%8);p=out/"instruct-qkv.safetensors";p.write_bytes(struct.pack("<Q",len(hh))+hh+b"".join(parts));print("subset",p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest());(out/"holdout-receipt.json").write_text(json.dumps(receipt,indent=2))
