import sys,pathlib,hashlib,json,gzip,base64,collections,statistics,importlib.util
import numpy as np,zstandard as zstd
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fasta4088',base/'4088/producer.py');f=importlib.util.module_from_spec(spec);spec.loader.exec_module(f)
def sha(b):return hashlib.sha256(b).digest()
def uv(n):return f.uv(n)
ends={b'':0,b'\n':1,b'\r':2,b'\r\n':3}
rev={v:k for k,v in ends.items()}
def parsecompact(b,core,side):
 assert b[:4]==b'FAL2';count,p=f.readuv(b,4);out=bytearray()
 for _ in range(count):
  n,p=f.readuv(b,p);h=b[p:p+n];p+=n;cw=b[p:p+32];p+=32;canonical=b[p:p+32];p+=32
  flag=b[p];p+=1;assert flag<=1;body=f.restore(core[cw]);assert sha(body)==canonical
  if flag:
   sw=b[p:p+32];original=b[p+32:p+64];p+=64;mask=np.unpackbits(np.frombuffer(side[sw],dtype=np.uint8),bitorder='big')[:len(body)]
   a=np.frombuffer(body,dtype=np.uint8);body=np.where(mask,a|32,a).astype(np.uint8).tobytes();assert sha(body)==original
  n,p=f.readuv(b,p);pos=0;out.extend(h)
  for _ in range(n):
   width,p=f.readuv(b,p);count,p=f.readuv(b,p);e=rev[b[p]];p+=1
   for _ in range(count):out.extend(body[pos:pos+width]);pos+=width;out.extend(e)
  assert pos==len(body)
 assert p==len(b);return bytes(out)
def grouping(m,codec,cap):
 entries=sorted(m.items());group=bytearray();index=bytearray();n=0;groups=0;compressed=0
 for h,b in entries:
  if group and len(group)+len(b)>cap:compressed+=len(codec.compress(bytes(group)));group.clear();groups+=1
  index.extend(h+uv(groups)+uv(len(group))+uv(len(b)));group.extend(b);n+=1
 if group:compressed+=len(codec.compress(bytes(group)));groups+=1
 return {'groups':groups,'compressedPayloadBytes':compressed,'directoryBytes':len(index),'compressedDirectoryBytes':len(codec.compress(bytes(index)))}
def main(root):
 results=[];codec=zstd.ZstdCompressor(level=3)
 for p in sorted(root.glob('*.fa.gz')):
  wire=p.read_bytes();raw=gzip.decompress(wire);recs=f.parse(raw)
  core={};side={};layout=[];compact=bytearray(b'FAL2'+uv(len(recs)));names=collections.Counter();lengths=[];canonicalSet=set();sourceSet=set();hdr=0;nruns=0;lower=0
  for h,body,lines in recs:
   lengths.append(len(body));names[h[1:].split()[0]]+=1;hdr+=len(h);nruns+=len(lines)
   upper=body.upper();a=np.frombuffer(body,dtype=np.uint8);u=np.frombuffer(upper,dtype=np.uint8);mask=a!=u;lower+=int(mask.sum());assert np.array_equal(a,np.where(mask,u|32,u))
   enc=f.stored(upper);cw=sha(enc);cs=sha(upper);original=sha(body);core.setdefault(cw,enc);canonicalSet.add(cs);sourceSet.add(original)
   flag=bool(mask.any());sw=bytes(32);casePath=''
   if flag:
    bits=np.packbits(mask,bitorder='big').tobytes();sw=sha(bits);side.setdefault(sw,bits);casePath='/case-'+sw.hex()
   layout.append({'Header':base64.b64encode(h).decode(),'CorePath':'/core-'+cw.hex(),'CasePath':casePath,'CoreWireSHA':list(cw),'CaseWireSHA':list(sw),'CanonicalSHA':list(cs),'OriginalSHA':list(original),'Runs':[{'LineBytes':l,'Count':n,'Ending':bytes.fromhex(e).decode()}for l,e,n in lines]})
   compact.extend(uv(len(h))+h+cw+cs+bytes([int(flag)]))
   if flag:compact.extend(sw+original)
   compact.extend(uv(len(lines)))
   for l,e,n in lines:compact.extend(uv(l)+uv(n)+bytes([ends[bytes.fromhex(e)]]))
  assert parsecompact(bytes(compact),core,side)==raw
  j=json.dumps({'Version':1,'Records':layout},separators=(',',':')).encode()
  bodyBytes=sum(len(b)for b in core.values())+sum(len(b)for b in side.values())
  individually=sum(len(codec.compress(b))for b in core.values())+sum(len(codec.compress(b))for b in side.values())
  grouped={str(cap):{'core':grouping(core,codec,cap),'case':grouping(side,codec,cap)}for cap in (65536,1048576,4194304)}
  lengths.sort()
  results.append({'name':p.name,'wireSHA':sha(wire).hex(),'wireBytes':len(wire),'rawSHA':sha(raw).hex(),'rawBytes':len(raw),'records':len(recs),'distinctNames':len(names),'duplicateNames':sum(v-1 for v in names.values()),'distinctBodies':len(sourceSet),'distinctCanonical':len(canonicalSet),'distinctCoreObjects':len(core),'distinctCaseObjects':len(side),'bodyBytes':sum(lengths),'headersBytes':hdr,'runs':nruns,'lengthP50':lengths[len(lengths)//2],'lengthP95':lengths[int(len(lengths)*.95)],'lowercaseBytes':lower,'uniqueFAS1CaseBytes':bodyBytes,'currentJSONLayoutBytes':len(j),'currentJSONSHA':sha(j).hex(),'currentJSONZstd3Bytes':len(codec.compress(j)),'compactLayoutBytes':len(compact),'compactSHA':sha(bytes(compact)).hex(),'compactZstd3Bytes':len(codec.compress(bytes(compact))),'individualCompressedBytes':individually,'grouped':grouped})
 return results
if __name__=='__main__':print(json.dumps(main(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
