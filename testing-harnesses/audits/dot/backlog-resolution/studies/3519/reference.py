import pathlib,sys,json,hashlib,struct,lzma,collections
p=pathlib.Path(__file__).parent.parent/'3512/reference.py';s=p.read_text();exec(s[:s.index('results=[]')])
base=pathlib.Path(sys.argv[1]);d=base/'zs-squashfs3511';producer=json.load(open(pathlib.Path(__file__).parent.parent/'3518/out/result.json'))
old=SQ.decode
def vli(b,i):
 n=0
 for j in range(9):
  x=b[i];i+=1;n|=(x&127)<<(7*j)
  if x<128:return n,i
 raise ValueError("VLI")
results=[]
for profile in producer['rows']:
 streams={}
 def capture(v,p,maxsize):
  o=old(v,p,maxsize)
  if v.codec==4:streams.setdefault(sha(p),(p,o))
  return o
 SQ.decode=capture;v=SQ(d/(profile['name']+'-a.sqfs'))
 def walk(ref):
  n=v.inode(ref);v.xattrs(n)
  if n['ty'] in (1,8):
   for _,r,_,_ in v.directory(n):walk(r)
  elif n['ty'] in (2,9):v.file(n)
 walk(v.root);rows=[];chain=collections.Counter();controls=collections.Counter();oversize=0;multi=0
 for digest,(p,o) in streams.items():
  hs=(p[12]+1)*4;head=p[12:12+hs];flags=head[1];i=2
  if flags&64:_,i=vli(head,i)
  if flags&128:_,i=vli(head,i)
  fl=[]
  for _ in range((flags&3)+1):
   typ,i=vli(head,i);k,i=vli(head,i);prop=head[i:i+k];i+=k;fl.append((typ,prop.hex()))
  assert fl[-1][0]==0x21;prop=int(fl[-1][1],16);dictionary=(2|(prop&1))<<(prop//2+11)if prop<40 else 0xffffffff
  chain[str([x[0]for x in fl])]+=1;oversize+=len(o)>dictionary
  off=12+hs;i=off;chunks=[];decoded=0
  while 1:
   ctl=p[i];i+=1
   if ctl==0:break
   if ctl in (1,2):n=int.from_bytes(p[i:i+2],'big')+1;i+=2;cp=n;i+=n;prop=None
   else:
    assert ctl>=128;n=((ctl&31)<<16)+int.from_bytes(p[i:i+2],'big')+1;cp=int.from_bytes(p[i+2:i+4],'big')+1;i+=4;prop=None
    if ctl>=192:prop=p[i];i+=1
    assert p[i]==0;i+=cp
   decoded+=n;controls[str(ctl)]+=1;chunks.append(dict(control=ctl,raw=n,compressed=cp,props=prop))
  assert decoded==len(o);multi+=len(chunks)>1
  pre=lzma.decompress(p[off:i],format=lzma.FORMAT_RAW,filters=[{'id':lzma.FILTER_LZMA2,'dict_size':dictionary}]);assert len(pre)==len(o)
  if len(fl)==1:assert pre==o
  rows.append(dict(xz_sha=digest,xz_size=len(p),raw_size=len(o),raw_sha=sha(o),filtered_sha=sha(pre),filters=fl,dictionary=dictionary,chunks=chunks))
 results.append(dict(profile=profile['name'],streams=len(rows),filter_chains=chain,controls=controls,decoded_larger_than_dictionary=oversize,multi_chunks=multi,rows=rows))
print(json.dumps(dict(profiles=results),indent=2))
