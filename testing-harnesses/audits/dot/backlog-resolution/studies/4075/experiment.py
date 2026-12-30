import pathlib,sys,json,hashlib,collections,contextlib,io,importlib.util,struct
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('int4074',base/'4074/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);j=x.j;m=x.m
def phys(b,codec,block):
 if codec==0:return b,{k:k for k in range(len(b)+1)},None
 p=0;out=bytearray();index={}
 while p<len(b):
  h=int.from_bytes(b[p:p+3],'little');end=p+3+(h>>1);assert end<=len(b);q=j.decode(b[p:end],codec,block)[0];index[p]=(len(out),len(q));out.extend(q);p=end
 index[p]=(len(out),0);return bytes(out),index,codec
def position(index,codec,v):
 if codec==0:return index[v[0]],1
 start,n=index[v[0]];assert 0<=v[1]<=n;return start+v[1],2
def byterle(b):
 r=x.Reader(b);out=bytearray();runs={}
 while r.p<len(b):
  p=r.p;runs[p]=len(out);h=r.byte()
  if h<128:out.extend(bytes([r.byte()])*(h+3))
  else:out.extend(r.take(256-h))
 runs[r.p]=len(out);return bytes(out),runs
def bits(b,n):return [bool(b[i//8]&(1<<(7-i%8)))for i in range(n)]
def repeated(g,k):
 out=[]
 for v in g[k]:
  if isinstance(v,int):out.append(v)
  else:
   p=0
   while p<len(v):n,p=m.varint(v,p);out.append(n)
 return out
def main(root,jar):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.build(root,pathlib.Path(jar))
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4074/out/result.json'));rows=[list(r.values())for r in map(json.loads,(root/'input.json').read_text().splitlines())];allrows=[]
 for f in receipt['files']:
  p=root/f['file'];b=p.read_bytes();info=j.inspect(p);assert info['sha']==f['sha'];codec=info['compression'];block=info['compressionBlock'];first=0;cases=[];maxskip=0;cross=0
  for si,st in enumerate(info['stripes']):
   off=st['offset']+st['index']+st['data'];sf=m.fields(j.decode(b[off:off+st['footer']],codec,block)[0]);enc=[m.one(m.fields(v),1,0)for v in sf[2]];ss={(k,c):b[o:o+n]for k,c,o,n,*_ in st['streams']}
   for c in range(1,7):
    nr=st['rows'];expected=[r[c-1]for r in rows[first:first+nr]];raw,idx,_=phys(ss[1,c],codec,block);vals,runs,counts=x.decode(raw,0 if enc[c]==0 else 2);runidx={p:(n,l)for p,_,n,l,k in runs};runidx[len(raw)]=(len(vals),0)
    has=(0,c)in ss
    if has:
     present,pidx,_=phys(ss[0,c],codec,block);vb,vr=byterle(present);valid=bits(vb,nr);assert valid==[v is not None for v in expected]
    else:valid=[True]*nr;assert all(v is not None for v in expected)
    entries=m.fields(j.decode(ss[6,c],codec,block)[0])[1];stride=info['rowIndexStride'];assert len(entries)==(nr+stride-1)//stride
    rank=[0]
    for z in valid:rank.append(rank[-1]+z)
    for g,e in enumerate(entries):
     v=repeated(m.fields(e),1);pos=0;a=g*stride;z=min(a+stride,nr);pres=[];offset=0
     if has:
      off,used=position(pidx,codec,v);pos+=used;skip,bit=v[pos:pos+2];pos+=2;assert bit<8 and off in vr
      offset=(vr[off]+skip)*8+bit;assert offset==a,(f['file'],si,c,g,v,offset,a);pres=v[:pos]
     off,used=position(idx,codec,v[pos:]);pos+=used;skip=v[pos];pos+=1;assert pos==len(v)
     i,n=runidx[off];assert i+skip==rank[a],(f['file'],si,c,g,v,i,skip,rank[a]);maxskip=max(maxskip,skip);cross+=skip>n
     got=vals[i+skip:i+skip+rank[z]-rank[a]];want=[q for q in expected[a:z]if q is not None];assert got==want
     mask=bytearray((z-a+7)//8)
     for k,q in enumerate(valid[a:z]):
      if q:mask[k//8]|=1<<(7-k%8)
     cases.append({'stripe':si,'column':c,'group':g,'rowStart':a,'rows':z-a,'nonNull':len(got),'encoding':enc[c],'positions':v,'skip':skip,'present':has,'sha':hashlib.sha256(bytes(mask)+b''.join(struct.pack('<q',v)for v in got)).hexdigest()})
   first+=st['rows']
  allrows.append({'file':f['file'],'sha':f['sha'],'codec':codec,'stride':info['rowIndexStride'],'cases':cases,'maxSkip':maxskip,'crossRunSkip':cross})
 print(json.dumps({'files':allrows},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
