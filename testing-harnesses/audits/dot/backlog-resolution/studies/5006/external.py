"""External htsget client + actual htslib fixture VCF; local test transport only."""
import base64,collections,gzip,hashlib,http.server,io,json,pathlib,re,struct,sys,tempfile,threading,urllib.parse,zlib
import htsget,pysam
root=pathlib.Path(sys.argv[1]);native=pathlib.Path(sys.argv[2]);raw=(root/'index.vcf').read_bytes();header=b''.join(l for l in raw.splitlines(keepends=True) if l.startswith(b'#'))
lines=[l for l in raw.splitlines(keepends=True) if l and not l.startswith(b'#')]
def parse(l):
 p=l.rstrip(b'\n').split(b'\t');beg=int(p[1])-1;end=beg+len(p[3]);m=re.search(rb'(?:^|;)END=(\d+)(?:;|$)',p[7])
 if m:end=int(m[1])
 return p[0].decode(),beg,end
meta=[parse(l) for l in lines]
assert (native/'full.vcf').read_bytes()==raw
assert (native/'header.vcf').read_bytes()==header
querymap={}
for i in range(48):
 c,a,b=meta[(i*131)%len(meta)];start=max(0,a-((i*7)%17));end=start+(1 if i%3==0 else 39 if i%3==1 else 250)
 b=(native/f'query{i:02d}.vcf').read_bytes();assert b.startswith(header)
 querymap[c,start,end]=b[len(header):].splitlines(keepends=True)
with pysam.VariantFile(str(root/'index.vcf')) as f:external=[(r.contig,r.start,r.stop) for r in f]
assert meta==external
def bgzf(b):
 co=zlib.compressobj(6,zlib.DEFLATED,-15);d=co.compress(b)+co.flush();size=18+len(d)+8;assert size<=65536
 return b'\x1f\x8b\x08\x04\0\0\0\0\0\xff\x06\0BC\x02\0'+struct.pack('<H',size-1)+d+struct.pack('<II',zlib.crc32(b),len(b))
eof=bgzf(b'');assert len(eof)==28
def inline(b,cls):return dict(url='data:application/octet-stream;base64,'+base64.b64encode(b).decode(),**{'class':cls})
class Service(http.server.BaseHTTPRequestHandler):
 def log_message(self,*a):pass
 def send(self,status,body,typ='application/json',headers={}):
  self.send_response(status);self.send_header('Content-Type',typ);self.send_header('Content-Length',str(len(body)))
  for k,v in headers.items():self.send_header(k,v)
  self.end_headers();self.wfile.write(body)
 def fail(self,status,k):self.send(status,json.dumps(dict(htsget=dict(error=k,message=k))).encode())
 def do_GET(self):
  u=urllib.parse.urlparse(self.path);q=urllib.parse.parse_qs(u.query)
  if u.path=='/variants/fixture':
   if q.get('format',['VCF'])[0]!='VCF':return self.fail(400,'UnsupportedFormat')
   if q.get('class',[''])[0]=='header':
    if len(set(q)-{'format','class'})>0:return self.fail(400,'InvalidInput')
    selected=[];header_only=True
   else:
    header_only=False;ref=q.get('referenceName',[None])[0]
    start=int(q.get('start',['0'])[0]);end=int(q.get('end',[str(2**32-1)])[0])
    if not 0<=start<=end<=2**32-1:return self.fail(400,'InvalidRange')
    if ref is not None and ref not in {c for c,_,_ in meta}:return self.fail(404,'NotFound')
    if ref is None:selected=(native/'full.vcf').read_bytes()[len(header):].splitlines(keepends=True)
    elif start==end:selected=[]
    else:selected=querymap[ref,start,end]
   hdr=bgzf(header);parts=[bgzf(b''.join(selected[i:i+64])) for i in range(0,len(selected),64)]
   body=b''.join(parts);key=hashlib.sha256(body).hexdigest();self.server.bodies[key]=body
   urls=[inline(hdr,'header')];at=0
   for block in parts:
    urls.append({'url':f'http://127.0.0.1:{self.server.server_port}/block/{key}','headers':{'Range':f'bytes={at}-{at+len(block)-1}'},'class':'body'});at+=len(block)
   if not header_only:urls.append(inline(eof,'body'))
   wire=hdr+body+(b'' if header_only else eof);self.server.last=(len(selected),len(parts),len(wire),len(body),hashlib.sha256(wire).hexdigest())
   self.send(200,json.dumps(dict(htsget=dict(format='VCF',urls=urls,md5=hashlib.md5(wire).hexdigest()))).encode())
  elif u.path.startswith('/block/'):
   key=u.path.split('/')[-1];body=self.server.bodies.get(key);m=re.fullmatch(r'bytes=(\d+)-(\d+)',self.headers.get('Range',''))
   if body is None or not m:return self.fail(400,'InvalidInput')
   a,b=map(int,m.groups())
   if not 0<=a<=b<len(body):return self.fail(400,'InvalidRange')
   self.server.range_count+=1;self.send(206,body[a:b+1],'application/octet-stream',{'Content-Range':f'bytes {a}-{b}/{len(body)}'})
  else:self.fail(404,'NotFound')
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Service);server.bodies={};server.range_count=0
threading.Thread(target=server.serve_forever,daemon=True).start()
url=f'http://127.0.0.1:{server.server_port}/variants/fixture'
r=[]
try:
 for i in range(48):
  c,a,b=meta[(i*131)%len(meta)];start=max(0,a-((i*7)%17));end=start+(1 if i%3==0 else 39 if i%3==1 else 250)
  expected=[l for l,(cc,aa,bb) in zip(lines,external) if cc==c and aa<end and bb>start]
  out=io.BytesIO();before=server.range_count
  htsget.get(url,out,reference_name=c,start=start,end=end,data_format='VCF',max_retries=0,timeout=5)
  wire=out.getvalue();assert gzip.decompress(wire)==header+b''.join(expected);assert hashlib.sha256(wire).hexdigest()==server.last[-1];assert server.range_count-before==server.last[1]
  with tempfile.NamedTemporaryFile(suffix='.vcf.gz') as tmp:
   tmp.write(wire);tmp.flush()
   with pysam.VariantFile(tmp.name) as f:got=[(v.contig,v.start,v.stop) for v in f]
  assert got==[parse(l) for l in expected]
  r.append(dict(kind='region',reference=c,start=start,end=end,records=len(got),body_blocks=server.last[1],wire_bytes=len(wire),body_bytes=server.last[3],wireSHA=server.last[-1],exact=True))
 # Full and header-only controls use actual official client.
 for suffix in ('','?class=header'):
  out=io.BytesIO();htsget.get(url+suffix,out,data_format='VCF',max_retries=0,timeout=5)
  assert gzip.decompress(out.getvalue())==(header if suffix else raw)
  r.append(dict(kind='header' if suffix else 'full',records=0 if suffix else len(lines),wire_bytes=len(out.getvalue()),wireSHA=hashlib.sha256(out.getvalue()).hexdigest(),exact=True))
 out=io.BytesIO();htsget.get(url,out,reference_name=meta[0][0],start=meta[0][1],end=meta[0][1],data_format='VCF',max_retries=0,timeout=5)
 assert gzip.decompress(out.getvalue())==header;r.append(dict(kind='empty',exact=True))
 # Current protocol coordinates are uint32; confirm actual longrefs fixture is outside,
 # without calling external systems or claiming native interval limitation.
 longraw=(root/'longrefs.vcf').read_bytes();longrows=[parse(l) for l in longraw.splitlines(keepends=True) if l and not l.startswith(b'#')];assert min(a for _,a,_ in longrows)>2**32-1
 r.append(dict(kind='long-reference',sourceSHA=hashlib.sha256(longraw).hexdigest(),rows=len(longrows),min_start=min(a for _,a,_ in longrows),htsget_coordinate_domain='outside uint32',exact=True))
finally:server.shutdown();server.server_close()
for x in r:print(json.dumps(x,sort_keys=True))
print(json.dumps(dict(kind='summary',htsget=htsget.__version__,pysam=pysam.__version__,rawSHA=hashlib.sha256(raw).hexdigest(),records=len(lines),controls=len(r),range_calls=server.range_count),sort_keys=True))
