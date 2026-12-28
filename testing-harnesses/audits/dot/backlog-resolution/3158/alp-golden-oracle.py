import pathlib,sys,json,struct,hashlib,math,numpy as np,zstandard
exec(open('studies/3133/page-geometry.py').read().split('root=pathlib.Path(sys.argv[1])')[0])
def levels(b,n):
 p=0;out=[]
 while p<len(b):
  h=0
  for j in range(5):
   x=b[p];p+=1;h|=(x&127)<<(7*j)
   if not x&128:break
  else:raise ValueError('level run')
  k=h>>1;assert k>0
  if h&1:
   assert p+k<=len(b);out.extend((b[p+i]>>j)&1 for i in range(k) for j in range(8));p+=k
  else:
   assert p<len(b) and b[p] in (0,1);out.extend([b[p]]*k);p+=1
 assert len(out)>=n and len(out)<n+8;return out[:n]
def alp(data,width):
 assert len(data)>=7 and data[0:2]==b'\x00\x00';lg=data[2];assert 3<=lg<=15;n=struct.unpack_from('<i',data,3)[0];assert n>=0;vs=1<<lg;cnt=(n+vs-1)//vs;assert 7+cnt*4<=len(data);offs=list(struct.unpack_from('<'+'I'*cnt,data,7)) if cnt else []
 pos=7+cnt*4;out=bytearray();vectors=[];maxe=10 if width==4 else 18
 for i,off in enumerate(offs):
  assert 7+off==pos;sz=min(vs,n-i*vs);e,f,ne=struct.unpack_from('<BBH',data,pos);pos+=4;assert 0<=f<=e<=maxe and ne<=sz
  frame=struct.unpack_from('<i' if width==4 else '<q',data,pos)[0];bw=data[pos+width];pos+=width+1;assert bw<=width*8
  packed=(sz*bw+7)//8;assert pos+packed+ne*(2+width)<=len(data)
  v=int.from_bytes(data[pos:pos+packed],'little');pos+=packed;assert v>>(sz*bw)==0
  mask=(1<<bw)-1;values=[]
  for j in range(sz):
   d=(v>>(j*bw))&mask if bw else 0;code=frame+d;assert -(1<<(width*8-1))<=code<1<<(width*8-1)
   if width==4:
    a=np.float32(np.float32(code)*np.float32('1e'+str(f)));x=np.float32(a*np.float32('1e-'+str(e)));values.append(struct.pack('<f',x))
   else:
    a=float(code)*float('1e'+str(f));x=a*float('1e-'+str(e));values.append(struct.pack('<d',x))
  positions=list(struct.unpack_from('<'+'H'*ne,data,pos)) if ne else [];pos+=2*ne;assert len(set(positions))==ne and all(x<sz for x in positions)
  for j in positions:values[j]=data[pos:pos+width];pos+=width
  out.extend(b''.join(values));vectors.append(dict(n=sz,exponent=e,factor=f,width=bw,exceptions=ne,frame=frame))
 assert pos==len(data) and len(out)==n*width
 return n,lg,bytes(out),vectors
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert sha(b)=='b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0';foot=struct.unpack('<I',b[-8:-4])[0];r=Compact(b[-8-foot:-8]);meta=r.val(12);assert r.i==foot;control=json.load(open('studies/3157/out/control.json'));out=[]
zd=zstandard.ZstdDecompressor()
for gi,rg in enumerate(meta[4]):
 expected={}
 for ci,cc in enumerate(rg[1]):
  md=cc[3];width=4 if md.get(1)==4 else 8;start=md[9];end=start+md[7];a=start;decoded=bytearray();valid=[];pages=[]
  while a<end:
   q=Compact(b[a:end]);h=q.val(12);raw=b[a+q.i:a+q.i+h[3]];assert h[1]==0 and h[5][3]==3 and h[5][4]==3;enc=h[5][2];n=h[5][1]
   z=raw if md[4]==0 else zd.decompress(raw,max_output_size=h[2]);assert len(z)==h[2]
   ll=struct.unpack_from('<I',z)[0];assert 4+ll<=len(z);lv=levels(z[4:4+ll],n);val=z[4+ll:];valid+=lv
   if ci<2:assert enc==0 and len(val)==sum(lv)*width;decoded.extend(val);pages.append(dict(encoding=enc,values=sum(lv),value_sha=sha(val)))
   else:
    assert enc==10;nn,lg,d,vec=alp(val,width);assert nn==sum(lv);decoded.extend(d);pages.append(dict(encoding=enc,vector_log=lg,values=nn,encoded_bytes=len(val),value_sha=sha(val),decoded_sha=sha(d),vectors=vec))
   a+=q.i+h[3]
  assert a==end and len(valid)==rg[3] and len(decoded)==sum(valid)*width
  if ci<2:
   name='float_plain' if width==4 else 'double_plain';w=control['plain'][gi][name];assert sha(decoded)==w['sha'] and [i for i,x in enumerate(valid) if not x]==w['nulls'];expected[width]=(bytes(decoded),valid)
  else:
   want,lv=expected[width];assert valid==lv and bytes(decoded)==want,(gi,ci,next((i for i,(a,b) in enumerate(zip(decoded,want)) if a!=b),None));out.append(dict(group=gi,column=ci,width=width,rows=len(valid),nonnull=sum(valid),full_decoded_sha=sha(decoded),pages=pages))
print(json.dumps(out,indent=2))
