"""Source-derived sparseimage band controls; independent libmodi readback."""
import pathlib,sys,struct,hashlib,json,pymodi
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();b=(root/'hfsplus.sparseimage').read_bytes();q=json.load(open('studies/4589/out/result.json'))['rows'][1];assert sha(b)==q['sourceSHA'];h=b[:4096];band=q['bandBytes'];stored=[(i['index'],b[i['offset']:i['offset']+band]) for i in q['bands']];control=[(i,z) for i,z in stored if any(z)];assert len(control)==2 and [i for i,z in control]==[1,4];rows=[]
for name,total,order in [('omitted-zero',q['virtualBytes']//512,control),('reversed',q['virtualBytes']//512,list(reversed(control))),('large-sparse',(512<<20)//512,list(reversed(control)))]:
 hdr=bytearray(h);struct.pack_into('>I',hdr,16,total);struct.pack_into('>I',hdr,32,total);hdr[64:]=bytes(len(hdr)-64)
 for j,(i,z) in enumerate(order):struct.pack_into('>I',hdr,64+j*4,i)
 raw=bytes(hdr)+b''.join(z for _,z in order);p=out/(name+'.sparseimage');p.write_bytes(raw);v=pymodi.handle();v.open(str(p));size=v.get_media_size();assert size==total*512
 selects=[]
 for at in [0,31,band-17,band,band*2-9,band*3,4*band-77,size//2,size-257]:
  n=min(257,size-at)
  def expected(off,n):
   result=bytearray(n)
   for i,z in order:
    lo=max(off,(i-1)*band);hi=min(off+n,i*band)
    if hi>lo:result[lo-off:hi-off]=z[lo-(i-1)*band:hi-(i-1)*band]
   return bytes(result)
  got=v.read_buffer_at_offset(n,at);assert got==expected(at,n);selects.append(dict(offset=at,bytes=n,sha=sha(got)))
 virtualSHA=None
 if name!='large-sparse':
  full=v.read_buffer_at_offset(size,0);assert sha(full)==q['virtualSHA'];virtualSHA=sha(full)
 v.close();rows.append(dict(file=p.name,sourceSHA=sha(raw),sourceBytes=len(raw),virtualBytes=size,virtualSHA=virtualSHA,bandBytes=band,storedBands=[dict(index=i,offset=4096+j*band,sha=sha(z)) for j,(i,z) in enumerate(order)],selected=selects))
print(json.dumps(dict(rows=rows),separators=(',',':')))
