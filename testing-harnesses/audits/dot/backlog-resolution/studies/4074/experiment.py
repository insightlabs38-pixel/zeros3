import pathlib,sys,json,hashlib,subprocess,importlib.util,random,collections,struct
import pyorc,pyarrow as pa,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('source3999',base/'3999/experiment.py');s=importlib.util.module_from_spec(spec);spec.loader.exec_module(s)
spec=importlib.util.spec_from_file_location('java4007',base/'4007/experiment.py');j=importlib.util.module_from_spec(spec);spec.loader.exec_module(j);m=j.m
WIDTH=list(range(1,25))+[26,28,30,32,40,48,56,64]
def zig(v):return (v>>1)^-(v&1)
def signed_byte(n):return n-256 if n>=128 else n
class Reader:
 def __init__(self,b):self.b=b;self.p=0
 def take(self,n):
  assert n>=0 and self.p+n<=len(self.b)
  b=self.b[self.p:self.p+n];self.p+=n;return b
 def byte(self):return self.take(1)[0]
 def uv(self):
  u=0
  for k in range(10):
   b=self.byte();u|=(b&127)<<(7*k)
   if b<128:assert u<1<<64;return u
  raise ValueError('varint')
 def sv(self):return zig(self.uv())
 def packed(self,n,w):
  b=self.take((n*w+7)//8);v=int.from_bytes(b,'big');shift=len(b)*8;mask=(1<<w)-1;out=[]
  for _ in range(n):shift-=w;out.append((v>>shift)&mask)
  return out
def decode(b,version):
 r=Reader(b);out=[];runs=[];counts=collections.Counter()
 while r.p<len(b):
  p=r.p;start=len(out);h=r.byte()
  if version==0:
   if h<128:
    d=signed_byte(r.byte());v=r.sv();row=[v+i*d for i in range(h+3)];kind='v1Run'
   else:row=[r.sv()for _ in range(256-h)];kind='v1Literal'
  else:
   k=h>>6
   if k==0:
    n=(h&7)+3;v=zig(int.from_bytes(r.take(((h>>3)&7)+1),'big'));row=[v]*n;kind='short'
   else:
    wc=(h>>1)&31;n=((h&1)<<8|r.byte())+1;w=WIDTH[wc]
    if k==1:row=[zig(v)for v in r.packed(n,w)];kind='direct'
    elif k==2:
     h2,h3=r.byte(),r.byte();bw=(h2>>5)+1;pw=WIDTH[h2&31];gw=(h3>>5)+1;pn=h3&31;v=int.from_bytes(r.take(bw),'big');sign=1<<(bw*8-1);base=-(v^sign)if v&sign else v
     row=r.packed(n,w);assert pw+gw<=64;patches=r.packed(pn,next(x for x in WIDTH if x>=pw+gw));i=0;gap=0
     for patch in patches:
      g,u=patch>>pw,patch&((1<<pw)-1);gap+=g
      if g==255 and u==0:continue
      i+=gap;assert i<n;row[i]|=u<<w;gap=0
     assert gap==0;row=[base+v for v in row];kind='patched'
    else:
     v=r.sv();d=r.sv();row=[v];kind='delta'
     if n>1:row.append(v+d)
     if n>2:
      if wc==0:row.extend(v+i*d for i in range(2,n))
      else:
       for q in r.packed(n-2,w):row.append(row[-1]+(-q if d<0 else q))
  assert all(-(1<<63)<=v<1<<63 for v in row)
  out.extend(row);counts[kind]+=1;runs.append((p,r.p,start,len(row),kind))
 return out,runs,counts
def build(root,jar):
 t,digest=s.table();rows=[];rng=random.Random(4074);names=['size','lines','signed','repeat','delta','patched'];schema='struct<'+','.join(n+':bigint'for n in names)+'>'
 orig=t.to_pylist()
 for k in range(6400):
  a=orig[k%len(orig)];size=a['size'];lines=a['stats']['lines']
  v=[size,lines,(-size if k%2 else size),((k//7)%11)-5,k*k//3,-2000+rng.randrange(64)+(1<<36 if k%257==0 else 0)]
  if k%23==0:v[2]=None
  if 1024<=k<1280:v[1]=None
  if k%19==0:v[4]=None
  rows.append(tuple(v))
 root.mkdir(exist_ok=True);data=root/'input.json';data.write_text(''.join(json.dumps(dict(zip(names,r)),separators=(',',':'))+'\n'for r in rows))
 paths=[]
 for ver in ('0.11','0.12'):
  for codec in ('NONE','ZSTD'):
   p=root/f'java-{ver}-{codec}.orc';cmd=['java','-Xmx256m','-jar',str(jar),'--define',f'orc.write.format={ver}','--define',f'orc.compress={codec}','--define','orc.row.index.stride=1000','--define','orc.stripe.size=65536','--define','orc.encoding.strategy=COMPRESSION','convert','-s',schema,'-o',str(p),str(data)]
   q=subprocess.run(cmd,capture_output=True,text=True,timeout=120);assert q.returncode==0,(q.stdout[-1000:],q.stderr[-1000:]);paths.append(p)
 for codec in ('NONE','ZSTD'):
  p=root/f'pyorc-{codec}.orc'
  with p.open('wb')as f:
   with pyorc.Writer(f,schema,stripe_size=65536,row_index_stride=1000,compression=getattr(pyorc.CompressionKind,codec),compression_block_size=4096,memory_block_size=4096)as w:w.writerows(rows)
  paths.append(p)
 results=[];total=collections.Counter()
 for p in paths:
  with p.open('rb')as f:assert list(pyorc.Reader(f))==rows
  q=orc.ORCFile(p);assert q.read().to_pylist()==[dict(zip(names,a))for a in rows]
  info=j.inspect(p);raw=p.read_bytes();counts=collections.Counter();offset=0;streams=[]
  for stripe in info['stripes']:
   st=stripe['offset']+stripe['index']+stripe['data'];sf=m.fields(j.decode(raw[st:st+stripe['footer']],info['compression'],info['compressionBlock'])[0])
   enc=[m.one(m.fields(f),1,0)for f in sf[2]]
   for k,c,off,n,*_ in stripe['streams']:
    if k!=1 or c==0:continue
    assert enc[c] in (0,2);b=j.decode(raw[off:off+n],info['compression'],info['compressionBlock'])[0];expected=[a[c-1]for a in rows[offset:offset+stripe['rows']]if a[c-1] is not None]
    got,runs,stat=decode(b,0 if enc[c]==0 else 2);assert got==expected,(p.name,c,len(got),len(expected),next((i for i,(a,z)in enumerate(zip(got,expected))if a!=z),None));counts.update(stat)
    streams.append({'column':c,'stripeRowStart':offset,'rows':stripe['rows'],'encoding':enc[c],'dataBytes':len(b),'values':len(got),'valueSHA':hashlib.sha256(b''.join(struct.pack('<q',v)for v in got)).hexdigest(),'runs':dict(stat)})
   offset+=stripe['rows']
  total.update(counts);results.append({'file':p.name,'sha':info['sha'],'bytes':info['bytes'],'rows':offset,'stripes':len(info['stripes']),'counts':dict(counts),'streams':streams})
 print(json.dumps({'sourceManifest':digest,'inputSHA':hashlib.sha256(data.read_bytes()).hexdigest(),'rows':len(rows),'counts':dict(total),'files':results},sort_keys=True,separators=(',',':')))
if __name__=='__main__':build(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]))
