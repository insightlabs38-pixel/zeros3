"""Original upstream HDF5 filter bodies: atomic Nbit, historical Fletcher and explicit integer scale."""
import pathlib,sys,json,hashlib,zlib,struct,math,collections
import numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4487/reference.py').read_text();exec(s[s.index('def fletcher'):s.index('rows=[]\nfor q in')])
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('def decode(')])
s=pathlib.Path('studies/4416/reference.py').read_text();exec(s[s.index('def geometry('):s.index('rows=[]\nfor q in')])
def nbit(v,p):
 assert len(p)==8 and p[0]==8 and p[3]==1
 if p[1]:return v,v
 count,elem,order,prec,off=p[2],p[4],p[5],p[6],p[7];assert 0<prec<=elem*8 and off+prec<=elem*8 and len(v)==count*prec//8+1
 z=int.from_bytes(v,'big');shift=len(v)*8;mask=(1<<prec)-1;values=[]
 for _ in range(count):shift-=prec;values.append((z>>shift&mask)<<off)
 assert z&((1<<shift)-1)==0
 raw=b''.join(x.to_bytes(elem,'little' if order==0 else 'big') for x in values);rr=0
 for x in values:rr=rr<<prec|(x>>off&mask)
 return raw,(rr<<shift).to_bytes(len(v),'big')
def scale(v,p):
 elem=p[4];signed=bool(p[5]);order='little' if p[6]==0 else 'big';count=p[2];bits=elem*8;assert p[0]==2 and p[3]==0 and p[1]>0
 nb=int.from_bytes(v[:4],'little');assert v[4]==8 and not any(v[13:21]);base=int.from_bytes(v[5:13],'little',signed=signed);fillraw=(p[8]|p[9]<<32)&((1<<bits)-1);fill=fillraw-(1<<bits) if signed and fillraw&(1<<(bits-1)) else fillraw
 assert nb==p[1]
 if nb==bits:values=[int.from_bytes(v[i:i+elem],'little',signed=signed) for i in range(21,len(v),elem)];assert len(values)==count;return b''.join(x.to_bytes(elem,order,signed=signed) for x in values),v
 z=int.from_bytes(v[21:],'big');shift=(len(v)-21)*8;mask=(1<<nb)-1;vs=[]
 for _ in range(count):shift-=nb;x=(z>>shift)&mask;vs.append(fill if p[7] and x==mask else base+x)
 assert z&((1<<shift)-1)==0;raw=b''.join(x.to_bytes(elem,order,signed=signed) for x in vs);rr=0
 for x in vs:rr=rr<<nb|(mask if p[7] and x==fill else x-base)
 return raw,v[:21]+(rr<<shift).to_bytes(len(v)-21,'big')
def szip(v,p):
 opts,block,bits,line=p;width=8 if bits>=32 else bits;stride=width//8;logical=int.from_bytes(v[:4],'little')//stride;rsi=(line+block-1)//block;pad=rsi*block;count=math.ceil(logical/line)*pad;flags=8 if opts&32 else 0
 x,recipe=decode(v[4:],width,block,rsi,count,flags);assert encode(x,recipe,width,block,rsi,flags)==v[4:]
 codes=[]
 for i in range(0,count,pad):
  n=min(line,logical-len(codes));part=x[i:i+n];codes.extend(part);assert all(y==(part[-1] if flags else 0) for y in x[i+n:i+pad])
 raw=np.asarray(codes,dtype=np.dtype(('<' if opts&8 else '>')+'u'+str(stride))).tobytes()
 if bits>=32:raw=np.frombuffer(raw,dtype=np.uint8).reshape(bits//8,-1).T.copy().tobytes()
 new,_=canonical(x,width,block,rsi,flags)
 return raw,v[:4]+encode(x,recipe,width,block,rsi,flags),new==v[4:]
rows=[]
for q in json.load(open('studies/4494/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];ds=[]
 for d in q['datasets']:
  cs=[]
  for c in d['chunks']:
   if 'rawSHA' not in c or any(f['id'] not in (1,2,3,4,5,6) for f in d['filters']):cs.append(dict(coordinates=c['coordinates'],held=True));continue
   wire=b[c['offset']:c['offset']+c['wireBytes']];assert sha(wire)==c['wireSHA'];v=wire;stages=[];legacyCheck=0;canonicalZlib=True;canonicalSZIP=True
   for j in reversed(range(len(d['filters']))):
    if c['mask']&(1<<j):continue
    f=d['filters'][j];k=f['id'];p=f['params'];old=v
    if k==1:
     obj=zlib.decompressobj();v=obj.decompress(v)+obj.flush();assert obj.eof and not obj.unused_data and not obj.unconsumed_tail;new=zlib.compress(v,p[0]);canonicalZlib &= new==old;again=old
    elif k==2:v=unshuffle(v,p[0]);again=shuffle(v,p[0])
    elif k==3:
     h=fletcher(v[:-4]);alt=h[:2][::-1]+h[2:][::-1];assert v[-4:] in (h,alt);legacyCheck+=v[-4:]!=h;again=v;v=v[:-4]
    elif k==4:v,again,canon=szip(v,p);canonicalSZIP &= canon
    elif k==5:v,again=nbit(v,p)
    else:v,again=scale(v,p)
    assert again==old,(q['file'],d['path'],k);stages.append(dict(id=k,rawBytes=len(v),rawSHA=sha(v),wireSHA=sha(old)))
   assert sha(v)==c['rawSHA'],(q['file'],d['path'],c['coordinates'],sha(v),c['rawSHA'])
   cs.append(dict(coordinates=c['coordinates'],held=False,legacyChecksum=legacyCheck,canonicalZlib=canonicalZlib,canonicalSZIP=canonicalSZIP,stages=stages,wireSHA=c['wireSHA'],rawSHA=c['rawSHA'],wireBytes=len(wire)))
  ds.append(dict(path=d['path'],chunks=cs));print(q['file'],d['path'],len(cs),file=sys.stderr,flush=True)
 rows.append(dict(file=q['file'],datasets=ds))
allc=[c for r in rows for d in r['datasets'] for c in d['chunks']];print(json.dumps(dict(rows=rows,qualified=sum(not c['held'] for c in allc),held=sum(c['held'] for c in allc),legacyChecksum=sum(c.get('legacyChecksum',0) for c in allc),noncanonicalZlib=sum(not c.get('canonicalZlib',True) for c in allc),noncanonicalSZIP=sum(not c.get('canonicalSZIP',True) for c in allc)),separators=(',',':')))
