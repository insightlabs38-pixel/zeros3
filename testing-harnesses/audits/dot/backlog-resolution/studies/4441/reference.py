"""Independent selective CCSDS RSI pages, exact original/code truth and external libaec decode."""
import collections,ctypes as C,hashlib,json,math,pathlib,random,struct,sys
import numpy as np
sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text()
s=s[s.index('class Bits:'):s.index('rows=[]\nfor q in')]
s=s.replace('rd=Bits(b);out=[];recipe=[];prev=0;i=0','rd=Bits(b);out=[];recipe=[];prev=0;i=0;marks=[]')
s=s.replace('  code=rd.read(idbits);first=i%rsi==0;', '  if i%rsi==0:marks.append((i*block,rd.at))\n  code=rd.read(idbits);first=i%rsi==0;')
s=s.replace(' tail=len(b)*8-rd.at;', ' marks.append((len(out),rd.at))\n tail=len(b)*8-rd.at;')
s=s.replace('return out,recipe','return out,recipe,marks')
exec(s)
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')])
roots=[pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2])]
def bytespan(w,a,b):
 lo=a//8;hi=(b+7)//8
 return w[lo:hi]
def normalize(z,a,b):
 n=b-a; left=a%8; pad=(-n)%8
 v=(int.from_bytes(z,'big')>>(len(z)*8-left-n)) & ((1<<n)-1)
 return (v<<pad).to_bytes((n+7)//8,'big')
def codes(x):return np.asarray(x,dtype='>u4').tobytes()
allrows=[]
for ix,study in enumerate((4408,4412)):
 for q in json.load(open(f'studies/{study}/out/result.json'))['rows']:
  src=(roots[ix]/q['file']).read_bytes();assert sha(src)==q['sourceSHA'];w=src[q['wireOffset']:q['wireOffset']+q['wireBytes']];assert sha(w)==q['wireSHA']
  width,block,rsi,count=(q[k] for k in ('width','block','rsi','count'))
  x,recipe,marks=decode(w,width,block,rsi,count);assert sha(codes(x[:count]))==q['codeSHA'];assert encode(x,recipe,width,block,rsi)==w
  rng=random.Random(4441);queries=[(0,1),(count-1,1),(0,count)]
  for _ in range(48):
   start=rng.randrange(count);n=min(count-start,rng.choice([1,5,32,257,4096]));queries.append((start,n))
  variants=[]
  for group in (1,4,16):
   pages=[]
   for i in range(0,len(marks)-1,group):
    a,bit=marks[i];b,end=marks[min(i+group,len(marks)-1)];b=min(count,b)
    if a>=count:break
    z=bytespan(w,bit,end);n=normalize(z,bit,end);expected=x[a:b]
    stride=1 if width<=8 else 2 if width<=16 else 3 if width<=24 else 4
    ext,_=aec_call(n,(b-a)*stride,width,block,rsi,q['flags'],True)
    assert len(ext)==(b-a)*stride and [int.from_bytes(ext[j:j+stride],'big') for j in range(0,len(ext),stride)]==expected,(q['file'],group,a,b,bit,end)
    # Independent bit grammar also accepts the rebased page including strict tail padding.
    xx,_,_=decode(n,width,block,rsi,b-a);assert xx[:b-a]==expected
    pages.append(dict(a=a,b=b,bit=bit,end=end,sha=sha(z),codeSHA=sha(codes(expected))))
   # Fixed-width durable manifest estimate: trusted header and per-page range + digest.
   header=struct.pack('>4sIIIIIQQ32s',b'ARP1',width,block,rsi,group,len(pages),count,len(w),bytes.fromhex(q['wireSHA']))
   directory=header+b''.join(struct.pack('>QQQQ32s',p['a'],p['b'],p['bit'],p['end'],bytes.fromhex(p['sha'])) for p in pages)
   read=work=base=0;selected=[]
   for a,n in queries:
    spans=[p for p in pages if p['a']<a+n and p['b']>a];assert spans
    yy=[];nb=0
    for p in spans:
     z=bytespan(w,p['bit'],p['end']);assert sha(z)==p['sha'];nb+=len(z)
     lo=max(a,p['a']);hi=min(a+n,p['b']);yy.extend(x[lo:hi]);work+=p['b']-p['a']
    assert yy==x[a:a+n]
    if n<count:read+=nb;base+=len(w)
    selected.append([a,n,nb,sha(codes(yy))])
   variants.append(dict(group=group,pages=pages,directoryBytes=len(directory),directorySHA=sha(directory),selectedRead=read,fullRead=base,decodeWork=work,queries=selected))
  allrows.append(dict(file=q['file'],sourceStudy=study,count=count,width=width,block=block,rsi=rsi,wireBytes=len(w),wireSHA=q['wireSHA'],rsis=len(marks)-1,unaligned=sum(b%8!=0 for _,b in marks[:-1]),variants=variants))
  print(q['file'],len(marks)-1,'RSI',file=sys.stderr,flush=True)
print(json.dumps(dict(rows=allrows,samples=sum(r['count'] for r in allrows),wireBytes=sum(r['wireBytes'] for r in allrows),summary=[dict(group=g,pages=sum(len(r['variants'][j]['pages']) for r in allrows),directoryBytes=sum(r['variants'][j]['directoryBytes'] for r in allrows),selectedRead=sum(r['variants'][j]['selectedRead'] for r in allrows),fullRead=sum(r['variants'][j]['fullRead'] for r in allrows)) for j,g in enumerate((1,4,16))]),separators=(',',':')))
