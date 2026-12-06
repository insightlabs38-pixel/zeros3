#!/usr/bin/env python3
"""Charge actual framed patch bytes; verify complete and bounded replay."""
import hashlib,os,pathlib,struct,subprocess,sys,time,statistics
from itertools import zip_longest
P=pathlib.Path(sys.argv[1]); T=P/'patch-work'; T.mkdir(exist_ok=True)
A=P/'artifacts'
Z=['zstd','-q','-f','-T1']
H=lambda b:hashlib.sha256(b).digest()
U=lambda n: (bytes([n]) if n<128 else bytes([(n&127)|128])+U(n>>7))
def take(b,p):
 v=0
 for s in range(0,35,7):
  if p>=len(b): break
  x=b[p]; p+=1; v|=(x&127)<<s
  if x<128:return v,p
 raise ValueError('bad length')
def frame(parts):
 return b''.join(U(len(x))+x for x in parts)
def compress(dat,base,level):
 src=T/'target'; out=T/'z'; src.write_bytes(dat)
 opts=[]
 if base:
  bp=T/'base';bp.write_bytes(base);opts=['--patch-from='+str(bp)]
 subprocess.run(Z+[f'-{level}']+opts+['-o',str(out),str(src)],check=True,stdout=subprocess.DEVNULL)
 return out.read_bytes()
def dec(dat,base,out_size):
 src=T/'z'; out=T/'result'; src.write_bytes(dat)
 opts=[]
 if base:
  bp=T/'base';bp.write_bytes(base);opts=['--patch-from='+str(bp)]
 subprocess.run(Z+['-d']+opts+['-o',str(out),str(src)],check=True,stdout=subprocess.DEVNULL)
 r=out.read_bytes()
 if len(r)!=out_size: raise ValueError('bad output size')
 return r
def xor(a,b):
 return bytes(x^y for x,y in zip_longest(a,b[:len(a)],fillvalue=0))
def zip_parts(xs,ys,level,allow_xor=False):
 stream=bytearray(); used=False; worst=0; rlen=0
 ls=[]
 for x,y in zip(xs,ys):
  if x==y and y:
   enc,typ=b'',3
  elif not x: enc,typ=b'',0
  else:
   enc,typ=compress(x,b'',level),0
   if y:
    z=compress(x,y,level)
    if len(z)<len(enc):enc,typ=z,1
    if allow_xor:
     z=compress(xor(x,y),b'',level)
     if len(z)<len(enc):enc,typ=z,2
  n=len(x)
  if typ:
   used=True; rlen+=len(y)
  worst=max(worst,(len(y) if typ else 0)+n)
  stream+=bytes([typ])+U(n)+U(len(enc))+enc
  ls.append((typ,n,len(enc)))
 return bytes(stream),used,worst,ls,rlen
def unzip_parts(stream,ys):
 pos=0; ret=[]
 for y in ys:
  typ=stream[pos];pos+=1
  n,pos=take(stream,pos)
  z,pos=take(stream,pos)
  enc=stream[pos:pos+z];pos+=z
  if typ==3:r=y
  elif n==0:r=b''
  else:
   r=dec(enc,y if typ==1 else b'',n)
   if typ==2:r=xor(r,y)
  if len(r)!=n:raise ValueError('target size')
  ret.append(r)
 if pos!=len(stream):raise ValueError('trailing bytes')
 return ret
def vertical_to_packed(v):
 shape,*lanes=v
 m,p=take(shape,0); end=p+m
 out=bytearray(shape[:end]); cnt,p=take(shape,end);out+=U(cnt)
 starts=[0]*len(lanes)
 for _ in range(cnt):
  lens=[]
  for lane in lanes:
   n,p=take(shape,p);lens.append(n)
  component=bytearray(b''.join(map(U,lens)))
  for j,n in enumerate(lens):
   off=starts[j];component+=lanes[j][off:off+n];starts[j]+=n
  out+=U(len(component))+component
 if p!=len(shape) or starts!=list(map(len,lanes)):raise ValueError('bad lane geometry')
 return bytes(out)
def load(path,kind):
 if kind in ('raw','packed'): return [(path/kind).read_bytes()]
 if kind=='vertical':return [(path/'shape').read_bytes()]+[x.read_bytes() for x in sorted(path.glob('lane*'))]
 if kind=='raw64':
  b=(path/'raw').read_bytes()
  return [b[i:i+65536] for i in range(0,len(b),65536)]
 raise ValueError(kind)
def cases():
 yield 'tune','Newtonsoft.Json-13.0.2','Newtonsoft.Json-13.0.3'
 yield 'heldout','Newtonsoft.Json-13.0.3','Newtonsoft.Json-13.0.4'
 yield 'tune','System.Collections.Immutable-9.0.3','System.Collections.Immutable-9.0.4'
 yield 'heldout','System.Collections.Immutable-10.0.3','System.Collections.Immutable-10.0.4'
 yield 'larger-change','System.Collections.Immutable-9.0.4','System.Collections.Immutable-10.0.4'
def main():
 print('scope\tbase\ttarget\tmode\tlevel\tbytes\tbase_bytes_max\tlargest_span\tenc_ms\tdec_ms\tlanes\texact',flush=True)
 for scope,b,x in cases():
  base,target=(A/(u+'.dll') for u in (b,x))
  for lev in (3,9):
   for mode in ('raw:none','raw:patch','raw:xor','raw64:xor','packed:patch','vertical:none','vertical:patch','vertical:xor'):
    kind,alg=mode.split(':'); xs=load(target,kind); ys=load(base,kind)
    ys=([b'']*len(xs) if alg=='none' else (ys+[b'']*len(xs))[:len(xs)])
    t0=time.perf_counter()
    wire,used,worst,lanes,bs=zip_parts(xs,ys,lev,alg=='xor')
    prefix=b'LR63'+bytes([('raw','raw64','packed','vertical').index(kind)])+U(len(xs))
    prefix+=H((target/'raw').read_bytes())
    if used:prefix+=H((base/'raw').read_bytes())
    enc=(time.perf_counter()-t0)*1000
    clocks=[]
    for _ in range(3):
     now=time.perf_counter(); v=unzip_parts(wire,ys)
     got=vertical_to_packed(v) if kind=='vertical' else b''.join(v)
     expect=(target/('packed' if kind in ('packed','vertical') else 'raw')).read_bytes()
     if got!=expect:raise ValueError((x,mode,'exact mismatch'))
     clocks.append((time.perf_counter()-now)*1000)
    print(scope,b,x,mode,lev,len(prefix)+len(wire),bs,worst,round(enc,3),round(statistics.median(clocks),3),','.join('/'.join(map(str,l)) for l in lanes),'yes',sep='\t',flush=True)
if __name__=='__main__':main()
