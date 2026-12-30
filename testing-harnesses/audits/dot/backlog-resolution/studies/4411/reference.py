"""Independent canonical CCSDS encoder from source values, no stored mode recipe."""
import pathlib,sys,json,hashlib,math,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('rows=[]\nfor q in')])
def canonical(values,width,block,rsi):
 idbits=3 if width<=8 else 4 if width<=16 else 5;rawid=(1<<idbits)-1;limit=(1<<width)-1;kmax=rawid-2
 # Producer extends the final partial block with its last sample.
 values=list(values);values.extend([values[-1]]*((-len(values))%block));nb=len(values)//block;parts=[];prev=0
 for i in range(nb):
  seq=values[i*block:(i+1)*block];first=i%rsi==0
  if first:prev=seq[0];seq=seq[1:]
  mapped=[]
  for v in seq:mapped.append(forward(prev,v,limit));prev=v
  parts.append(mapped)
 i=0;kprev=0;recipe=[];extra=0
 while i<nb:
  mapped=parts[i];first=i%rsi==0
  if not any(mapped):
   boundary=i+min(rsi-i%rsi,64-(i%rsi)%64);end=i+1
   while end<min(boundary,nb) and not any(parts[end]):end+=1
   run=end-i
   if run>4 and (end==boundary or end==nb):
    fs=4
    if end==nb and end<boundary:extra=(boundary-end)*block
   elif run>=5:fs=run
   else:fs=run-1
   recipe.append([0,0,fs]);i=end;continue
  costs=[sum((d>>k)+k+1 for d in mapped) for k in range(kmax+1)];sl=min(costs);ks=[k for k,v in enumerate(costs) if v==sl];kprev=min(ks,key=lambda k:(abs(k-kprev),k));unc=len(mapped)*width;mm=([0] if first else [])+mapped
  se=1+sum((mm[j]+mm[j+1])*(mm[j]+mm[j+1]+1)//2+mm[j+1]+1 for j in range(0,len(mm),2))
  if sl<unc:code=kprev+1 if sl<se else 0
  else:code=rawid if unc<=se else 0
  recipe.append([code,1 if code==0 else -1,0]);i+=1
 if extra:values.extend([values[-1]]*extra)
 return encode(values,recipe,width,block,rsi),recipe
rows=[]
for q in json.load(open('studies/4408/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();wire=b[q['wireOffset']:q['wireOffset']+q['wireBytes']];assert sha(wire)==q['wireSHA'];x,old=decode(wire,q['width'],q['block'],q['rsi'],q['count']);again,new=canonical(x[:q['count']],q['width'],q['block'],q['rsi']);assert sha(np.asarray(x[:q['count']],dtype='>u4').tobytes())==q['codeSHA']
 rows.append(dict(file=q['file'],wireBytes=len(wire),wireSHA=q['wireSHA'],canonicalBytes=len(again),canonicalSHA=sha(again),exact=again==wire,oldModes=len(old),newModes=len(new),identicalModes=old==new));print(q['file'],again==wire,old==new,file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'exact':sum(r['exact'] for r in rows),'wireBytes':sum(r['wireBytes'] for r in rows)},separators=(',',':')))
