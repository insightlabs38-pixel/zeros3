import hashlib,json,zlib,pathlib,struct,sys
raw=pathlib.Path(sys.argv[1]).read_bytes();off=0;rows=[];parts=[]
while off<len(raw):
 assert raw[off:off+3]==b"\x1f\x8b\x08" and raw[off+3]&4
 xlen=struct.unpack_from("<H",raw,off+10)[0];p=off+12;end=p+xlen;size=None
 while p<end:
  tag=raw[p:p+2];n=struct.unpack_from("<H",raw,p+2)[0];p+=4;assert p+n<=end
  if tag==b"BC":assert n==2 and size is None;size=struct.unpack_from("<H",raw,p)[0]+1
  p+=n
 assert p==end and size is not None and size<=65536 and off+size<=len(raw)
 b=raw[off:off+size];d=zlib.decompressobj(31);plain=d.decompress(b,65537);assert d.eof and not d.unused_data and len(plain)<=65536
 rows.append({"offset":off,"stored":size,"decoded":len(plain),"virtual_start":off<<16,"sha256":hashlib.sha256(b).hexdigest()});parts.append(plain);off+=size
p=b"".join(parts);assert p.startswith(b"BAM\x01")
print(json.dumps(dict(members=len(rows),stored=len(raw),decoded=len(p),empty=sum(x["decoded"]==0 for x in rows),plain_sha256=hashlib.sha256(p).hexdigest(),rows=rows),indent=2))
