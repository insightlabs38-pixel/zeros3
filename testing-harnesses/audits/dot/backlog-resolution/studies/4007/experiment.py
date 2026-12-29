import pathlib,sys,json,importlib.util
import pyarrow as pa,pyarrow.orc as orc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('orc3996',base/'3996/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def decode(b,kind,block):
 if kind!=2:return m.decode(b,kind,block)
 p=0;out=[];orig=0
 while p<len(b):
  assert p+3<=len(b);h=int.from_bytes(b[p:p+3],'little');p+=3;n=h>>1;assert n>0 and p+n<=len(b)
  raw=b[p:p+n];p+=n
  if h&1:q=raw;orig+=1
  else:
   expected,_=m.varint(raw,0);assert expected<=block
   q=pa.Codec('snappy').decompress(raw,decompressed_size=expected,asbytes=True);assert len(q)==expected
  out.append(q)
 return b''.join(out),len(out),orig
def inspect(path):
 b=path.read_bytes();assert b[:3]==b'ORC';psstart=len(b)-1-b[-1];ps=m.fields(b[psstart:-1]);fl=m.one(ps,1);ml=m.one(ps,5,0);kind=m.one(ps,2,0);block=m.one(ps,3,256<<10)
 fstart=psstart-fl;f=m.fields(decode(b[fstart:psstart],kind,block)[0]);types=len(f[4]);rows=m.one(f,6,0)
 with open(path,'rb')as fd:
  reader=pyorc.Reader(fd);assert len(reader)==rows and reader.num_of_stripes==len(f[3]);pyr=[len(reader.read_stripe(i))for i in range(reader.num_of_stripes)]
  writer=str(reader.writer_id);version=str(reader.writer_version);stride=reader.row_index_stride
 try:
  rd=orc.ORCFile(path);assert rd.nrows==rows and rd.nstripes==len(f[3]);arrow=True
 except (pa.ArrowException,NotImplementedError):arrow=False
 posEnd=3;stripeRows=0;stripes=[];counts={}
 for i,v in enumerate(f[3]):
  s=m.fields(v);off=m.one(s,1);il=m.one(s,2,0);dl=m.one(s,3,0);sl=m.one(s,4);nr=m.one(s,5,0)
  assert off>=posEnd and off+il+dl+sl<=fstart-ml and nr==pyr[i]
  sf=m.fields(decode(b[off+il+dl:off+il+dl+sl],kind,block)[0]);assert len(sf[2])==types
  p=off;streams=[]
  for v in sf[1]:
   a=m.fields(v);k=m.one(a,1,0);c=m.one(a,2,0);n=m.one(a,3,0)
   assert 0<=c<types and p+n<=off+il+dl
   if k>=6:assert p+n<=off+il
   else:assert p>=off+il
   plain,nc,no=decode(b[p:p+n],kind,block);streams.append([k,c,p,n,nc,no,m.sha(plain)])
   counts[k]=counts.get(k,0)+1;p+=n
  assert p==off+il+dl
  posEnd=p+sl;stripeRows+=nr;stripes.append({'offset':off,'index':il,'data':dl,'footer':sl,'rows':nr,'streams':streams})
 assert stripeRows==rows
 return {'file':path.name,'sha':m.sha(b),'bytes':len(b),'compression':kind,'compressionBlock':block,'footerBytes':fl,'metadataBytes':ml,'postscriptBytes':len(b)-psstart,'types':types,'rows':rows,'rowIndexStride':stride,'writer':writer,'writerVersion':version,'arrowMetadataReader':arrow,'streamKinds':counts,'stripes':stripes}
def main(root):
 results=[inspect(p)for p in sorted(root.glob('*.orc'))]
 print(json.dumps({'pyarrow':pa.__version__,'pyorc':pyorc.__version__,'files':results},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
