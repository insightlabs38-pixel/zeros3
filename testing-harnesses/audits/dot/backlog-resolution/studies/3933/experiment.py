"""Page-aligned rolling grouping exact immutable byte geometry (not native physical cost)."""
import pathlib,tempfile,sys,json,hashlib,collections
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3912'))
from experiment import run as produce,sha
def group(raw,pages,lo,maxlen,mask,percol):
 result=[];start=end=0;h=0
 def emit(a,b):
  assert a<b and b-a<=256*1024
  result.append((sha(raw[a:b]),b-a))
 def flush():
  nonlocal start,end,h
  if start<end:emit(start,end)
  start=end;h=0
 def gap(a,b):
  for x in range(a,b,256*1024):emit(x,min(x+256*1024,b))
 at=0;prev=None
 for row in sorted(pages,key=lambda x:x['offset']):
  a=row['offset'];b=a+row['length'];key=(row['group'],row['col'])
  assert a>=at and b<=len(raw) and sha(raw[a:b])==row['sha']
  if a>at:
   flush();gap(at,a);start=end=a
  if percol and prev is not None and prev!=key:flush();start=end=a
  if a!=end:assert start==end;start=end=a
  if b-a>maxlen:
   flush();gap(a,b);start=end=b
  else:
   if end>start and b-start>maxlen:flush();start=end=a
   end=b;h=((h<<1)+int.from_bytes(bytes.fromhex(row['sha'])[:8],'little'))&((1<<64)-1)
   if end-start>=lo and h&mask==0:flush()
  prev=key;at=b
 flush();gap(at,len(raw))
 assert sum(n for _,n in result)==len(raw)
 return result
def run(base):
 prior=json.load(open('/tmp/zs-resume/studies/3912/out/result.json'))
 var=json.load(open('/tmp/zs-resume/studies/3929/out/result.json'))
 natural=produce(base)
 assert natural==prior
 output=[]
 for mode,files,directory in [('fixed-rg',prior['files'],base),('cdc-rg',var['files'],pathlib.Path(sys.argv[2]))]:
  groups=collections.defaultdict(list)
  for f in files:groups[(f.get('group',0),f['dictionary'],f['mode'])].append(f)
  for (rg,d,m),versions in sorted(groups.items()):
   for label,lo,hi,mask,percol in [('page',1,256*1024,0,False),('16-128-global',16384,131072,1,False),('32-128-global',32768,131072,1,False),('64-256-global',65536,262144,3,False),('32-128-column',32768,131072,1,True)]:
    chunks=[]
    for f in versions:
     raw=(directory/f['file']).read_bytes();assert sha(raw)==f['sha']
     g=group(raw,f['pages'],lo,hi,mask,percol)
     chunks.append(dict(version=f['version'],pieces=len(g),rows=g))
    unique={h:n for c in chunks for h,n in c['rows']};output.append(dict(group_geometry=mode,group=rg,dictionary=d,mode=m,policy=label,unique_raw=sum(unique.values()),unique_chunks=len(unique),total_extents=sum(c['pieces']for c in chunks),files=[dict(version=c['version'],pieces=c['pieces'])for c in chunks]))
 return output
if __name__=='__main__':
 with tempfile.TemporaryDirectory(prefix='zs-group3933-',dir=sys.argv[1])as d:
  print(json.dumps(run(pathlib.Path(d)),sort_keys=True,separators=(',',':')))
