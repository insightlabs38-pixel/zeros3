"""External libaec controls derived from real quantized source arrays, plus bounded patterns."""
import pathlib,sys,json,hashlib,struct,ctypes as C,numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('rows=[]\nfor q in')])
def u(x):return int.from_bytes(x,'big')
a=json.load(open('studies/4408/out/result.json'))['rows'][1];b=(root/a['file']).read_bytes();wire=b[a['wireOffset']:a['wireOffset']+a['wireBytes']]
raw,_=aec_call(wire,a['count']*2,a['width'],a['block'],a['rsi'],a['flags'],True);source=np.frombuffer(raw,dtype='>u2').astype(np.uint64)
rows=[]
widths=[1,2,3,4,5,8,9,14,16,17,24,25,32]
for j,width in enumerate(widths):
 for mode in range(3):
  block=(8,16,32,64)[(j+mode)%4];rsi=(1,4,128)[mode];flags=14;mask=(1<<width)-1
  if mode==0:vals=(source[:4053]&mask).astype(np.uint64)
  elif mode==1:vals=np.concatenate([np.full(130,mask,dtype=np.uint64),np.zeros(129,dtype=np.uint64),np.arange(0,277,dtype=np.uint64)&mask,np.full(513,mask//2,dtype=np.uint64)])
  else:vals=(source[2000:9025]&mask).astype(np.uint64);vals[::37]=mask;vals[::53]=0
  samples=1 if width<=8 else 2 if width<=16 else 3 if width<=24 else 4
  raw=b''.join(int(x).to_bytes(samples,'big') for x in vals)
  wire,used=aec_call(raw,len(raw)*3+65536,width,block,rsi,flags,False);assert used==len(raw)
  decoded,used2=aec_call(wire,len(raw),width,block,rsi,flags,True);assert decoded==raw
  name=f'aec-w{width}-b{block}-r{rsi}-m{mode}.bin';(out/name).write_bytes(wire)
  rows.append(dict(file=name,count=len(vals),width=width,block=block,rsi=rsi,flags=flags,wireBytes=len(wire),wireSHA=sha(wire),codeSHA=sha(vals.astype('>u4').tobytes()),sourceSHA=sha(wire),wireOffset=0))
print(json.dumps({'rows':rows,'samples':sum(r['count'] for r in rows),'wireBytes':sum(r['wireBytes'] for r in rows)},separators=(',',':')))
