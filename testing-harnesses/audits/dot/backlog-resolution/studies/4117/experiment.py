import pathlib,sys,json,hashlib,importlib.util,bisect,random,collections
import numpy as np
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('fasta4088',base/'4088/producer.py');f=importlib.util.module_from_spec(spec);spec.loader.exec_module(f)
def sha(b):return hashlib.sha256(b).hexdigest()
class Layout:
 def __init__(self,records):
  self.extents=[];self.ends=[];self.total=0;self.bodies=[]
  for header,body,runs in records:
   ri=len(self.bodies);self.bodies.append(body)
   self.add(('header',header))
   off=0
   for ln,end,count in runs:
    end=bytes.fromhex(end)
    assert len(end)<=2 and end in (b'',b'\r',b'\n',b'\r\n') and ln>=0 and count>0
    assert (ln+len(end))*count>0
    self.add(('run',ri,off,ln,end,count));off+=ln*count
   assert off==len(body)
 def add(self,q):
  n=len(q[1]) if q[0]=='header' else (q[3]+len(q[4]))*q[5]
  if not n:return
  self.extents.append((self.total,q));self.total+=n;self.ends.append(self.total)
 def range(self,off,n):
  assert off>=0 and n>=0 and off+n<=self.total
  out=bytearray();reads=0;line_reads=0;body_bytes=0;end=off+n
  i=bisect.bisect_right(self.ends,off)
  while i<len(self.extents) and off<end:
   start,q=self.extents[i];u=max(off,start)-start;v=min(end,self.ends[i])-start
   if q[0]=='header':out.extend(q[1][u:v])
   else:
    _,ri,sem,ln,eol,count=q;w=ln+len(eol)
    a=sem+(u//w)*ln+min(u%w,ln);b=sem+(v//w)*ln+min(v%w,ln)
    data=self.bodies[ri][a:b];assert len(data)==b-a
    if b>a:reads+=1;body_bytes+=b-a
    for line in range(u//w,(v-1)//w+1):
     l=max(u-line*w,0);r=min(v-line*w,w)
     ls=min(l,ln);rs=min(r,ln)
     if rs>ls:
      at=sem+line*ln+ls-a;out.extend(data[at:at+rs-ls]);line_reads+=1
     if r>ln:out.extend(eol[max(0,l-ln):r-ln])
   off=start+v;i+=1
  assert len(out)==n
  return bytes(out),reads,line_reads,body_bytes
def run(root):
 results=[]
 for kind in ('unmasked','masked'):
  d=root/kind;meta=json.loads((root/(kind+'.json')).read_text())
  for source in meta['sources']:
   raw=(d/source['raw']['path']).read_bytes();assert sha(raw)==source['raw']['sha']
   m=json.loads((d/source['map']['path']).read_text());m=m if isinstance(m,list) else [m]
   records=[]
   for q in m:
    if kind=='unmasked':
     body=f.restore((d/'records'/(q['record']+'.fas')).read_bytes());assert sha(body)==q['record']
    else:
     body=f.restore((d/'core'/(q['core']+'.fas')).read_bytes());assert sha(body)==q['core']
     if q['case']:
      side=(d/'side'/(q['case']+'.case')).read_bytes();assert sha(side)==q['case']
      a=np.frombuffer(body,dtype=np.uint8);mask=np.unpackbits(np.frombuffer(side,dtype=np.uint8),bitorder='big')[:len(a)]
      body=np.where(mask,a|32,a).astype(np.uint8).tobytes()
    records.append((bytes.fromhex(q['header']),body,q['layout']))
   results.append(check(source['raw']['path'],raw,records))
 # Explicit controlled file layout is not a biological source claim.
 raw=b'>empty\r\n\r\n>mixed\nAC\r\nG\rT\n\nNNNN'
 records=f.parse(raw);results.append(check('controlled-mixed-layout',raw,records))
 return {'inventory':results,'totalFiles':len(results),'totalCases':sum(q['queries'] for q in results),'totalPhysicalBytes':sum(q['bytes'] for q in results),'selected':{str(n):{k:sum(q['selected'][str(n)][k]for q in results)for k in ('fileBytes','semanticBytes','lineReads','groupedReads')}for n in (1,7,4096,65536,1048576)}}
def check(name,raw,records):
 view=Layout(records);assert view.total==len(raw);whole,_,_,_=view.range(0,len(raw));assert whole==raw
 rng=random.Random(4117);results={};queries=1
 for n in (1,7,4096,65536,1048576):
  z=min(n,len(raw));cases=[0,len(raw)-z]+[rng.randrange(len(raw)-z+1)for _ in range(30)]
  counts=collections.Counter()
  for off in cases:
   got,reads,lines,body=view.range(off,z);assert got==raw[off:off+z];queries+=1
   counts.update(fileBytes=z,semanticBytes=body,lineReads=lines,groupedReads=reads)
  results[str(n)]=dict(counts)
 for p in (-1,len(raw)+1): 
  try:view.range(p,1)
  except AssertionError:pass
  else:raise AssertionError("out-of-range selection accepted")
 for p in [0,len(raw)]:assert view.range(p,0)==(b'',0,0,0)
 return {'name':name,'sha':sha(raw),'bytes':len(raw),'records':len(records),'extents':len(view.extents),'queries':queries,'selected':results}
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
