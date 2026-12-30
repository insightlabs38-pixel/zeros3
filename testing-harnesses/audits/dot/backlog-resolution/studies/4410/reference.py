"""Evidence for canonical CCSDS mode selection and compact exact recipe on actual producer streams."""
import pathlib,sys,json,collections,hashlib,zlib,numpy as np,math
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('rows=[]\nfor q in')])
source={q['file']:q for q in json.load(open('studies/4408/out/result.json'))['rows']};rows=[]
for q in json.load(open('studies/4409/out/result.json'))['rows']:
 m=source[q['file']];b=(root/q['file']).read_bytes();wire=b[m['wireOffset']:m['wireOffset']+m['wireBytes']];assert sha(wire)==q['wireSHA']
 x,recipes=decode(wire,q['width'],q['block'],q['rsi'],q['count']);width,block,rsi=q['width'],q['block'],q['rsi'];idbits=3 if width<=8 else 4 if width<=16 else 5;rawid=(1<<idbits)-1;limit=(1<<width)-1;kmax=rawid-2
 prev=0;i=0;kprev=0;stats=collections.Counter();compact=bytearray()
 for code,low,fs in recipes:
  first=i%rsi==0;run=1
  if code==0 and low==0:
   run=fs+1
   if run==5:run=min(rsi-i%rsi,64-(i%rsi)%64)
   elif run>5:run-=1
  seq=x[i*block:(i+run)*block]
  if first:prev=seq[0];seq=seq[1:]
  mapped=[]
  for v in seq:mapped.append(forward(prev,v,limit));prev=v
  if code==0 and low==0:
   assert not any(mapped);compact.extend((0,fs));stats['zeroRuns']+=1
  else:
   costs=[sum((v>>k)+1+k for v in mapped) for k in range(kmax+1)];split=min(costs);ks=[k for k,v in enumerate(costs) if v==split];unc=len(mapped)*width
   mm=([0] if first else [])+mapped;se=1+sum((mm[j]+mm[j+1])*(mm[j]+mm[j+1]+1)//2+mm[j+1]+1 for j in range(0,len(mm),2))
   if split<unc:
    if split<se:expected=ks[0]+1;alt=(min(ks,key=lambda k:(abs(k-kprev),k))+1)
    else:expected=alt=0
   else:expected=alt=rawid if unc<=se else 0
   stats['nonzero']+=1;stats['minCostMatches']+=int(code==expected or code>0 and code<rawid and expected>0 and expected<rawid and code-1 in ks);stats['lowestTieMatches']+=int(code==expected);stats['nearestTieMatches']+=int(code==alt);stats['splitTie']+=int(len(ks)>1)
   if code==0:assert low==1;compact.append(0x80)
   else:compact.append(code)
   kprev=min(ks,key=lambda k:(abs(k-kprev),k))
  i+=run
 # Compact only encodes original mode choices and exact zero run grammar;
 # actual final padding is independently verified as repeated last sample.
 assert i*block==len(x) and q['tailAllRepeat']
 r2=[];j=0
 while j<len(compact):
  c=compact[j];j+=1
  if c==0:r2.append([0,0,compact[j]]);j+=1
  elif c==0x80:r2.append([0,1,0])
  else:r2.append([c,-1,0])
 assert r2==recipes and encode(x,r2,width,block,rsi)==wire
 rows.append(dict(file=q['file'],wireBytes=len(wire),recipeBytes=len(compact),recipeZlib=len(zlib.compress(compact,9)),recipeSHA=sha(compact),recipeHex=compact.hex(),stats=dict(stats)))
print(json.dumps({'rows':rows,'wireBytes':sum(r['wireBytes'] for r in rows),'recipeBytes':sum(r['recipeBytes'] for r in rows),'recipeZlib':sum(r['recipeZlib'] for r in rows),'stats':dict(sum((collections.Counter(r['stats']) for r in rows),collections.Counter()))},separators=(',',':')))
