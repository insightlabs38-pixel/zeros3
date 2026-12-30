import sys,pathlib,gzip,tarfile,hashlib,json,collections,struct
import numpy as np
def sha(b):return hashlib.sha256(b).hexdigest()
def eol(line):
 if line.endswith(b'\r\n'):return line[:-2],b'\r\n'
 if line.endswith(b'\n'):return line[:-1],b'\n'
 if line.endswith(b'\r'):return line[:-1],b'\r'
 return line,b''
def parse(b):
 out=[];head=None;lines=[];seq=[]
 for line in b.splitlines(keepends=True):
  if line.startswith(b'>'):
   if head is not None:out.append((head,b''.join(seq),lines))
   head=line;seq=[];lines=[]
  else:
   assert head is not None and not line.startswith(b';');v,end=eol(line);seq.append(v)
   if lines and lines[-1][:2]==[len(v),end.hex()]:lines[-1][2]+=1
   else:lines.append([len(v),end.hex(),1])
 if head is not None:out.append((head,b''.join(seq),lines))
 assert out;return out
def uv(v):
 b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return bytes(b)
def readuv(b,p):
 v=0
 for k in range(10):
  q=b[p];p+=1;v|=(q&127)<<(7*k)
  if q<128:return v,p
 raise ValueError('varint')
def stored(v):
 a=np.frombuffer(v,dtype=np.uint8);lut=np.full(256,255,dtype=np.uint8)
 for i,c in enumerate(b'ACGT'):lut[c]=i
 codes=lut[a];bad=np.flatnonzero(codes==255);codes[bad]=0;pad=(-len(codes))%4
 if pad:codes=np.pad(codes,(0,pad))
 packed=((codes[0::4]<<6)|(codes[1::4]<<4)|(codes[2::4]<<2)|codes[3::4]).tobytes()
 exc=bytearray(uv(len(bad)));prev=0
 for at in bad:at=int(at);exc.extend(uv(at-prev));exc.append(v[at]);prev=at
 candidate=b'FAS1\x01'+uv(len(v))+packed+bytes(exc);raw=b'FAS1\x00'+uv(len(v))+v
 return candidate if len(candidate)<len(raw) else raw
def restore(b):
 assert b[:4]==b'FAS1';mode=b[4];n,p=readuv(b,5)
 if mode==0:assert len(b)-p==n;return b[p:]
 assert mode==1;k=(n+3)//4;v=np.frombuffer(b[p:p+k],dtype=np.uint8);p+=k;out=np.empty(k*4,dtype=np.uint8);lut=np.frombuffer(b'ACGT',dtype=np.uint8)
 for i in range(4):out[i::4]=lut[(v>>(6-2*i))&3]
 out=bytearray(out[:n].tobytes());count,p=readuv(b,p);at=0
 for i in range(count):d,p=readuv(b,p);at+=d;assert at<n;out[at]=b[p];p+=1
 assert p==len(b);return bytes(out)
def main(root,src):
 root=pathlib.Path(root);src=pathlib.Path(src);root.mkdir(exist_ok=True);raw=root/'raw';norm=root/'norm';raw.mkdir();norm.mkdir();data=root/'records';data.mkdir()
 whole=gzip.decompress((src/'sacCer3.fa.gz').read_bytes());assert sha(whole)=='6ff72f079c3268431fc514a1a88730f8290e717663d343fa8a3590af65c422c3'
 parts={}
 with tarfile.open(src/'chromFa.tar.gz','r:gz')as t:
  for m in t:
   if m.isfile():
    assert pathlib.Path(m.name).suffix=='.fa';parts[pathlib.Path(m.name).name]=t.extractfile(m).read()
 mainrecs=parse(whole);bySeq={sha(v) for _,v,_ in mainrecs};partSeq={sha(v)for b in parts.values()for _,v,_ in parse(b)};assert bySeq==partSeq and len(parts)==len(mainrecs)==17
 # Real separately packaged chromosome files and controlled layout change only.
 originals={'whole.fa':whole,**parts}
 rewrap=bytearray()
 for h,v,_ in reversed(mainrecs):rewrap.extend(eol(h)[0]+b'\r\n');rewrap.extend(b''.join(v[i:i+79]+b'\r\n'for i in range(0,len(v),79)))
 originals['rewrapped.fa']=bytes(rewrap)
 def rec(p):b=p.read_bytes();return {'path':str(p.relative_to(root)),'bytes':len(b),'sha':sha(b)}
 rawFiles=[];normFiles=[];sources=[];shared={}
 for name,b in sorted(originals.items()):
  p=raw/name;p.write_bytes(b);r=rec(p);rawFiles.append(r);recipe=[];result=bytearray()
  for h,v,layout in parse(b):
   key=sha(v)
   if key not in shared:
    f=data/(key+'.fas');f.write_bytes(stored(v));assert restore(f.read_bytes())==v;shared[key]=rec(f)
   q=restore((root/shared[key]['path']).read_bytes());assert q==v;result.extend(h);o=0
   for ln,end,count in layout:
    for _ in range(count):result.extend(q[o:o+ln]);o+=ln;result.extend(bytes.fromhex(end))
   assert o==len(q);recipe.append({'header':h.hex(),'record':key,'layout':layout})
  assert bytes(result)==b
  p=norm/(name+'.json');p.write_text(json.dumps(recipe,separators=(',',':'),sort_keys=True));m=rec(p);normFiles.append(m);sources.append({'raw':r,'map':m,'group':0})
 normFiles.extend(shared.values());print(json.dumps({'originalSHA':sha(whole),'rawFiles':rawFiles,'normalizedFiles':normFiles,'sources':sources,'shared':[list(shared.values())],'sourceRecords':len(mainrecs),'actualChromosomeFiles':len(parts),'rawBytes':sum(x['bytes']for x in rawFiles),'normalizedBytes':sum(x['bytes']for x in normFiles)},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
