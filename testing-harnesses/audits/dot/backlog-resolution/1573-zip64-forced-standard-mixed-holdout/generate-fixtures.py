import hashlib,io,json,os,struct,sys,zipfile
from pathlib import Path
out=Path(sys.argv[1]); owner=Path(sys.argv[2]); tool=Path(sys.argv[3])
inputs=[("tool.bin",tool.read_bytes()[:1<<20],zipfile.ZIP_STORED),("zeros3.go",owner.read_bytes(),zipfile.ZIP_DEFLATED)]
b=io.BytesIO()
with zipfile.ZipFile(b,"w",allowZip64=True) as z:
 for name,data,method in inputs:
  inf=zipfile.ZipInfo(name,(2026,1,1,0,0,0));inf.compress_type=method
  with z.open(inf,"w",force_zip64=True) as f:f.write(data)
raw=b.getvalue()
with zipfile.ZipFile(io.BytesIO(raw)) as z:
 assert z.testzip() is None
 # Independent stdlib directory location and exact original member metadata.
 off=z.start_dir; infos=z.infolist()
e=raw.rfind(b"PK\x05\x06");assert e>=0
central=bytearray()
p=off
for inf in infos:
 h=bytearray(raw[p:p+46]);assert h[:4]==b"PK\x01\x02"
 nl,xl,cl=struct.unpack_from("<HHH",h,28);end=p+46+nl+xl+cl
 name=raw[p+46:p+46+nl];oldextra=raw[p+46+nl:p+46+nl+xl];comment=raw[end-cl:end] if cl else b""
 assert not oldextra
 # Standard ZIP64 ordered entry extension even though values fit legacy fields.
 extra=struct.pack("<HHQQQI",1,28,inf.file_size,inf.compress_size,inf.header_offset,0)
 struct.pack_into("<H",h,6,45);struct.pack_into("<II",h,20,0xffffffff,0xffffffff)
 struct.pack_into("<H",h,30,len(extra));struct.pack_into("<H",h,34,0xffff);struct.pack_into("<I",h,42,0xffffffff)
 central.extend(h+name+extra+comment);p=end
assert p==e
record_pos=off+len(central)
record=struct.pack("<IQHHIIQQQQ",0x06064b50,44,45,45,0,0,len(infos),len(infos),len(central),off)
locator=struct.pack("<IIQI",0x07064b50,0,record_pos,1)
legacy=struct.pack("<IHHHHIIH",0x06054b50,0,0,0xffff,0xffff,0xffffffff,0xffffffff,0)
wide=raw[:off]+central+record+locator+legacy
p=out/"forced-small-wide.zip";p.write_bytes(wide)
with zipfile.ZipFile(p) as z:
 assert z.testzip() is None
 for name,data,_ in inputs: assert z.read(name)==data
manifest={"file":p.name,"size":len(wide),"sha256":hashlib.sha256(wide).hexdigest(),"entries":[{"name":n,"size":len(d),"sha256":hashlib.sha256(d).hexdigest()} for n,d,_ in inputs],"central":off,"central_size":len(central),"provenance":"Python stdlib generated force_zip64 local headers; APPNOTE ordered central ZIP64 fields plus standard EOCD/locator; Python verified every original member"}
(out/"manifest.json").write_text(json.dumps(manifest,indent=2)+"\n");print(json.dumps(manifest))
