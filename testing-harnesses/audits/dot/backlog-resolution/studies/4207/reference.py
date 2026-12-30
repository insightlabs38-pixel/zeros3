import bisect,collections,gzip,hashlib,json,pathlib,random,sys
root,long=map(pathlib.Path,sys.argv[1:3]);rows=json.loads(pathlib.Path('studies/4196/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
out=[]
for f in rows:
 folder=long if f['name'].startswith(('chicken-','insect-')) else root
 wire=(folder/f['name']).read_bytes();assert sha(wire)==f['wireSHA']
 b=gzip.decompress(wire) if f['name'].endswith('.gz') else wire;assert sha(b)==f['rawSHA']
 ls=b.splitlines(keepends=True);idx=offset=0;recs=[];heads=[]
 def take():
  global idx,offset
  q=ls[idx];idx+=1;offset+=len(q);return q.rstrip(b'\r\n')
 while idx<len(ls):
  st=offset;h=take();assert h.startswith(b'@');heads.append(h[1:]);n=0;sr=0
  while True:
   x=take()
   if x.startswith(b'+'):assert len(x)==1 or x[1:]==h[1:];break
   n+=len(x);sr+=1
  q=0;qr=0
  while q<n or qr==0:q+=len(take());qr+=1
  assert q==n
  recs.append((st,offset-st,sr+qr))
 assert len(recs)==f['records'] and offset==len(b)
 blocks=[];end=0;used=nr=runs=0
 for _,size,r in recs:
  if nr and (used+size>256*1024 or used+size>4*1024*1024 or nr>=4096 or runs+r>1<<18):
   blocks.append((end,used));used=nr=runs=0
  end+=1;used+=size;nr+=1;runs+=r
 if nr:blocks.append((end,used))
 ends=[e for e,_ in blocks];n=len(recs);rng=random.Random(4207)
 randoms=[rng.randrange(n) for _ in range(128)];start=rng.randrange(n)
 contiguous=[(start+i)%n for i in range(min(n,128))]
 byname=sorted(range(n),key=lambda i:(heads[i],i))
 namewindow=byname[start:start+128] or byname[:1]
 queries={'random':randoms,'contiguous':contiguous,'duplicate':[randoms[i%8] for i in range(128)],'name_order':namewindow}
 pp=[]
 for mode,ords in queries.items():
  ids=[bisect.bisect_right(ends,i) for i in ords];sizes=[blocks[i][1] for i in ids]
  output=0;digest=hashlib.sha256();singleScan=0;newScan=0;groups=collections.defaultdict(list)
  for i,block in zip(ords,ids):
   off,size,_=recs[i];digest.update(b[off:off+size]);output+=size;first=blocks[block-1][0] if block else 0
   local=i-first;singleScan+=local%32+1;groups[(block,local//32)].append(local)
  for (_,checkpoint),g in groups.items():newScan+=max(g)-checkpoint*32+1
  assert newScan<=singleScan
  pp.append(dict(mode=mode,ordinals=ords,outputBytes=output,outputSHA=digest.hexdigest(),singleDecodeBytes=sum(sizes),groupDecodeBytes=sum(blocks[i][1] for i in set(ids)),singleDecodeCalls=len(ords),groupDecodeCalls=len(set(ids)),singleGrammarRecords=singleScan,groupGrammarRecords=newScan))
 out.append(dict(file=f['name'],records=n,blocks=len(blocks),queries=pp))
print(json.dumps(out,separators=(',',':')))
