import sys,pathlib,json,hashlib,struct,zlib
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.orc as orc,zstandard as zstd
BASE=pathlib.Path(__file__).resolve().parent.parent
def sha(b):return hashlib.sha256(b).hexdigest()
def varint(b,p):
 v=0
 for i in range(10):
  assert p<len(b);q=b[p];p+=1
  assert i!=9 or q<=1
  v|=(q&127)<<(7*i)
  if not q&128:return v,p
 raise ValueError('varint')
def fields(b):
 p=0;out={}
 while p<len(b):
  k,p=varint(b,p);num,wire=k>>3,k&7;assert num
  if wire==0:v,p=varint(b,p)
  elif wire in (1,5):
   n=8 if wire==1 else 4;assert p+n<=len(b);v=b[p:p+n];p+=n
  elif wire==2:
   n,p=varint(b,p);assert p+n<=len(b);v=b[p:p+n];p+=n
  else:raise ValueError('wire')
  out.setdefault(num,[]).append(v)
 return out
def one(f,n,default=None):
 a=f.get(n,[]);assert len(a)<=1
 return a[0] if a else default
def decode(b,kind,block):
 if kind==0:return b,0,0
 assert kind in (1,5) and block>0
 p=0;pieces=[];original=0
 while p<len(b):
  assert len(b)-p>=3;h=int.from_bytes(b[p:p+3],'little');p+=3;n=h>>1;assert n and p+n<=len(b)
  raw=b[p:p+n];p+=n
  if h&1:q=raw;original+=1
  elif kind==1:
   d=zlib.decompressobj(-15);q=d.decompress(raw,block+1)+d.flush();assert d.eof and not d.unused_data and not d.unconsumed_tail
  else:q=zstd.ZstdDecompressor().decompress(raw,max_output_size=block)
  assert len(q)<=block;pieces.append(q)
 return b''.join(pieces),len(pieces),original
def bits(a):
 a=a.combine_chunks() if isinstance(a,pa.ChunkedArray) else a
 width=4 if pa.types.is_float32(a.type) else 8
 assert pa.types.is_floating(a.type)
 raw=memoryview(a.buffers()[1]);nulls=a.is_valid().to_pylist()
 return b''.join(raw[(a.offset+i)*width:(a.offset+i+1)*width] for i,x in enumerate(nulls) if x),nulls
def inspect(path,t):
 b=path.read_bytes();assert b[:3]==b'ORC'
 pslen=b[-1];assert pslen and pslen+1<=len(b)-3;psstart=len(b)-1-pslen
 ps=fields(b[psstart:-1]);fl=one(ps,1);ml=one(ps,5,0);kind=one(ps,2,0);block=one(ps,3,0);assert one(ps,8000,b'ORC')==b'ORC'
 fstart=psstart-fl;mstart=fstart-ml;assert 3<=mstart<=fstart<=psstart
 ft,fc,fo=decode(b[fstart:psstart],kind,block);f=fields(ft);assert one(f,1)==3 and one(f,6)==len(t) and 10 not in f
 types=[fields(x)for x in f[4]];assert len(types)==len(t.column_names)+1 and one(types[0],1)==12
 ids=[]
 for item in types[0][2]:
  if isinstance(item,int):ids.append(item)
  else:
   p=0
   while p<len(item):v,p=varint(item,p);ids.append(v)
 assert ids==list(range(1,len(types)))
 reader=orc.ORCFile(path);assert reader.nrows==len(t) and reader.nstripes==len(f[3])
 assert reader.read().equals(t)
 end=3;row=0;stripes=[];allstreams=0;chunks=0;orig=0;floatChecks=0;floatValues=0;floatByteRead=0
 target=t.column_names[0];targetId=1
 for j,si in enumerate(f[3]):
  s=fields(si);off=one(s,1);il=one(s,2);dl=one(s,3);sl=one(s,4);nr=one(s,5)
  assert off>=end and off+il+dl+sl<=mstart and nr>0 and row+nr<=len(t)
  sf,sc,so=decode(b[off+il+dl:off+il+dl+sl],kind,block);sf=fields(sf);assert len(sf[2])==len(types)
  pos=off;per=[0]*len(types);streamRows=[];dataSeen=set()
  for stream in sf[1]:
   st=fields(stream);k=one(st,1);col=one(st,2,0);ln=one(st,3,0)
   assert 0<=col<len(types) and ln>=0 and pos+ln<=off+il+dl
   if k==6 or k in (7,8):assert pos+ln<=off+il
   else:
    assert pos>=off+il
    per[col]+=ln
   raw,nc,no=decode(b[pos:pos+ln],kind,block);chunks+=nc;orig+=no;allstreams+=1
   if k==1 and pa.types.is_floating(t.schema.field(col-1).type) and col>0:
    expected,nulls=bits(t.column(col-1).slice(row,nr))
    assert raw==expected,(path.name,j,col,len(raw),len(expected))
    floatChecks+=1;floatValues+=len(expected)//(4 if pa.types.is_float32(t.schema.field(col-1).type) else 8)
    dataSeen.add(col);floatByteRead+=ln
   streamRows.append([k,col,pos,ln,nc,no,sha(raw)])
   pos+=ln
  assert pos==off+il+dl
  for col in range(1,len(types)):
   if pa.types.is_floating(t.schema.field(col-1).type) and t.column(col-1).slice(row,nr).null_count<nr:assert col in dataSeen
  assert reader.read_stripe(j,columns=[target]).column(0).equals(t.column(0).slice(row,nr).combine_chunks())
  stripes.append({'offset':off,'index':il,'data':dl,'footer':sl,'rows':nr,'columnDataBytes':per,'streams':streamRows})
  end=off+il+dl+sl;row+=nr
 assert row==len(t)
 return {'sha':sha(b),'bytes':len(b),'compression':kind,'compressionBlock':block,'footerBytes':fl,'metadataBytes':ml,'postscriptBytes':pslen+1,'stripes':stripes,'streams':allstreams,'compressionChunks':chunks,'originalChunks':orig,'floatChecks':floatChecks,'floatValues':floatValues,'floatStreamPhysicalBytes':floatByteRead,'wholeSelectedStripeBytes':sum(s['index']+s['data']+s['footer']for s in stripes),'oneColumnProjectionBytes':fl+ml+pslen+1+sum(s['footer']+s['columnDataBytes'][targetId]for s in stripes),'oneColumn':target}
def main():
 out=pathlib.Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
 pinned=BASE/'3947/out/observations-derived.parquet'
 receipt=json.load(open(BASE/'3947/out/result.json'));expected=next(v for v in receipt['files']if v['group']==32768 and v['encoding']=='plain'and v['codec']=='zstd(3)')
 assert sha(pinned.read_bytes())==expected['sha']
 t=pq.read_table(pinned);results=[]
 for stripe in (262144,1048576):
  for codec in ('uncompressed','zlib','zstd'):
   path=out/f'{stripe}-{codec}.orc'
   orc.write_table(t,path,stripe_size=stripe,compression=codec,compression_block_size=65536,row_index_stride=4096,batch_size=1024)
   r=inspect(path,t);r.update(stripeTarget=stripe,codec=codec);results.append(r)
 print(json.dumps({'pyarrow':pa.__version__,'zstandard':zstd.__version__,'sourceSHA':expected['sha'],'rows':len(t),'files':results},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main()
