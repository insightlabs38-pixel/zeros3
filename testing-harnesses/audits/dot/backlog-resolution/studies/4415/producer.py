"""Independent external signed/no-preprocess/restricted AEC controls."""
import pathlib,sys,json,hashlib,ctypes as C,numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('rows=[]\nfor q in')])
q=json.load(open('studies/4408/out/result.json'))['rows'][1];b=(root/q['file']).read_bytes();wire=b[q['wireOffset']:q['wireOffset']+q['wireBytes']];raw,_=aec_call(wire,q['count']*2,q['width'],q['block'],q['rsi'],q['flags'],True);src=np.frombuffer(raw,dtype='>u2').astype(np.uint64)
rows=[]
for width in (1,2,3,4,8,14,24,32):
 for flags in (6,7,15,30,31):
  if flags&16 and width>4:continue
  # Both actual source-derived modulo values and signed boundary/crossing controls.
  mask=(1<<width)-1;v=np.concatenate([np.full(97,mask,dtype=np.uint64),np.arange(0,263,dtype=np.uint64)&mask,src[100:1900]&mask,np.full(67,1<<(width-1),dtype=np.uint64)])
  block=32 if width%2==0 else 16;rsi=4
  samples=1 if width<=8 else 2 if width<=16 else 3 if width<=24 else 4
  # libaec signed input is sign-extended to storage word; witness keeps exact
  # raw width-bit patterns rather than conflating signed and unsigned values.
  storage=[]
  for n in v:
   x=int(n)
   if flags&1 and x&(1<<(width-1)):x|=((1<<(samples*8))-1)^mask
   storage.append(x.to_bytes(samples,'big'))
  raw=b''.join(storage)
  tried=[]
  for inputKind,raw1 in [('widthbits',b''.join(int(x).to_bytes(samples,'big') for x in v)),('signextended',raw)] if flags&1 and width%8 else [('native-width',raw)]:
   try:
    wire,used=aec_call(raw1,len(raw1)*4+65536,width,block,rsi,flags,False);assert used==len(raw1)
    outbytes,_=aec_call(wire,len(raw1),width,block,rsi,flags,True)
    got=np.asarray([int.from_bytes(outbytes[i:i+samples],'big')&mask for i in range(0,len(outbytes),samples)],dtype=np.uint64);assert np.array_equal(got,v)
    tried.append(dict(inputKind=inputKind,result="exact"))
    name=f'aec-w{width}-flags{flags}.bin';(out/name).write_bytes(wire);rows.append(dict(file=name,width=width,flags=flags,block=block,rsi=rsi,count=len(v),wireBytes=len(wire),wireSHA=sha(wire),codeSHA=sha(v.astype('>u4').tobytes()),sourceSHA=sha(wire),wireOffset=0,status='exact',tried=tried));break
   except AssertionError as e:tried.append(dict(inputKind=inputKind,result="refused",error=str(e)))
  else:rows.append(dict(width=width,flags=flags,status='external refused',tried=tried))

print(json.dumps({'rows':rows,'wireBytes':sum(q.get('wireBytes',0) for q in rows),'samples':sum(q.get('count',0) for q in rows)},separators=(',',':')))
