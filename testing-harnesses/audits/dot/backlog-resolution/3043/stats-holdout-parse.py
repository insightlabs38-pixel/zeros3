import pathlib,sys,struct,json,zlib,zstandard,numpy as np,math,hashlib
source=pathlib.Path('studies/3011/var-nullable-map.py').read_text();exec(source.split('def parse(root,oracle,capacity):')[0])
base=pathlib.Path(sys.argv[1]);results=[]
def readstats(root,fields):
 p=next((root/'__fragments').glob('*/__fragment_metadata.tdb'));b=p.read_bytes();foot=u64(b,len(b)-8);pos=len(b)-8-foot;ver,sz=struct.unpack_from('<IQ',b,pos);pos+=12+sz+2+8;assert ver==22;nt,last,ts,dl=struct.unpack_from('<QQBB',b,pos);pos+=18+fields*24+8;tabs=[struct.unpack_from('<'+'Q'*fields,b,pos+i*fields*8) for i in range(8)];data={}
 for x in range(4,8):
  for k in range(fields):data[x,k],_=tile(b,tabs[x][k],'gzip',True)
 return p,nt,data

def fixed(data,t,k,n,width,fmt):
 b=data[t,k];a,z=struct.unpack_from('<QQ',b);assert a==n*width and z==0 and len(b)==16+a;return struct.unpack_from('<'+fmt*n,b,16)
def var(data,t,k,n):
 b=data[t,k];a,z=struct.unpack_from('<QQ',b);assert a==n*8 and len(b)==16+a+z;offs=list(struct.unpack_from('<'+'Q'*n,b,16))+[z];assert offs[0]==0 and offs==sorted(offs);return [b[16+a+x:16+a+y] for x,y in zip(offs,offs[1:])]
def sums(data,t,k,fmt):
 b=data[t,k];n=u64(b,0);assert len(b)==8+8*n;return struct.unpack_from('<'+fmt*n,b,8)
p,n,data=readstats(base/'zs-tiledb-stats3042',5);oracle=json.load(open('studies/3042/out/result.json'))['rows'];mi,ma=fixed(data,4,0,n,2,'h'),fixed(data,5,0,n,2,'h');sm,nul=sums(data,6,0,'q'),sums(data,7,0,'Q');lmi,lma=var(data,4,1,n),var(data,5,1,n);fmi,fma=fixed(data,4,2,n,8,'d'),fixed(data,5,2,n,8,'d');fsm=sums(data,6,2,'d');rows=[]
def ftext(x):return 'nan' if math.isnan(x) else ('+inf' if x==math.inf else ('-inf' if x==-math.inf else x))
for i,r in enumerate(oracle):
 assert nul[i]==r['nulls'] and sm[i]==r['sum'];assert (mi[i],ma[i])==((0,0) if not r['nonnull'] else (r['min'],r['max']));assert (lmi[i].decode(),lma[i].decode())==(r['label_min'],r['label_max']);f=np.frombuffer(bytes.fromhex(r['float_values_hex']),dtype='<f8');ordered=f[~np.isnan(f)];assert (len(ordered)==0 and math.isnan(fmi[i]) and math.isnan(fma[i])) or (fmi[i]==ordered.min() and fma[i]==ordered.max());assert math.isnan(fsm[i]);rows.append(dict(tile=i,nulls=nul[i],fixed_min_raw=mi[i],fixed_max_raw=ma[i],fixed_sum=sm[i],valid_minmax=bool(r['nonnull']),label_min=lmi[i].decode(),label_max=lma[i].decode(),float_min=ftext(fmi[i]),float_max=ftext(fma[i]),float_sum=ftext(fsm[i]),float_min_bits=struct.pack('<d',fmi[i]).hex(),float_max_bits=struct.pack('<d',fma[i]).hex(),float_sum_bits=struct.pack('<d',fsm[i]).hex()))
results.append(dict(source='null-empty-nonfinite',fragment=p.parent.name,rows=rows))
p,n,data=readstats(base/'zs-tiledb-filter3037',10);out=[]
for idx,width,fmt in [(0,4,'i'),(3,8,'d')]:
 b=(p.parent/f'a{idx}.tdb').read_bytes();pos=0;mi,ma=fixed(data,4,idx,n,width,fmt),fixed(data,5,idx,n,width,fmt);s=sums(data,6,idx,'q' if width==4 else 'd');assert sums(data,7,idx,'Q')==();rows=[]
 for i in range(n):
  c=u64(b,pos);pos+=8;raw=b''
  for _ in range(c):
   o,w,m=struct.unpack_from('<III',b,pos);pos+=12;assert m==0 and o==w;raw+=b[pos:pos+w];pos+=w
  vals=np.frombuffer(raw,dtype='<i4' if width==4 else '<f8');assert mi[i]==vals.min() and ma[i]==vals.max()
  if width==4:assert s[i]==int(vals.sum());rows.append(dict(tile=i,min=mi[i],max=ma[i],sum=s[i],exact=True))
  else:
   reference=math.fsum(vals);err=s[i]-reference;ulp=int.from_bytes(struct.pack('<d',s[i]),'little')-int.from_bytes(struct.pack('<d',reference),'little');assert abs(err)<1e-6;rows.append(dict(tile=i,min=mi[i],max=ma[i],producer_sum=s[i],fsum=reference,absolute_error=err,ulp_difference=ulp,producer_bits=struct.pack('<d',s[i]).hex(),fsum_bits=struct.pack('<d',reference).hex()))
 assert pos==len(b);out.append(dict(field='int32' if width==4 else 'float64',rows=rows))
results.append(dict(source='finite-typed',fragment=p.parent.name,fields=out));print(json.dumps(results,indent=2))
