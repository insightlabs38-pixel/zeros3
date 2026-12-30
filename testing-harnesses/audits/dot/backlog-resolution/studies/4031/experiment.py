import pathlib,sys,json,hashlib,importlib.util,contextlib,io
import pyorc,pyarrow as pa,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,path):s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
x=load('ties4028',base/'4028/experiment.py');y=x.x.x;m=load('wire4008',base/'4008/experiment.py')

def java_tail(b):
 assert b[:3]==b'ORC';pss=len(b)-1-b[-1];ps=b[pss:-1];p=m.m.fields(ps);kind=m.m.one(p,2,0);bs=m.m.one(p,3,256<<10);fl=m.m.one(p,1);ml=m.m.one(p,5,0);fs=pss-fl;ms=fs-ml
 footer=m.m.decode(b[fs:pss],kind,bs)[0];meta=m.m.decode(b[ms:fs],kind,bs)[0];f=m.m.fields(footer)
 assert not f.get(10) and m.m.one(f,11,0) in (0,1,2)
 # This experiment is restricted to known non-temporal root and scalar types.
 assert all(m.m.one(m.m.fields(raw),1,0) in (4,7,12)for raw in f[4])
 return {'kind':kind,'block':bs,'ps':ps,'footer':footer,'meta':meta,'fields':f,'bodyEnd':ms,'psStart':pss}
def one(f,k):return m.m.one(f,k,None)
def signed(v):return (v>>1)^-(v&1)
def sv(k,v):assert -(1<<63)<=v<(1<<63);return m.vf(k,(v<<1)^(v>>63))
def merge(raws):
 fs=[m.m.fields(raw)for raw in raws];counts=[one(f,1)for f in fs];assert all(n is not None for n in counts)
 stat=m.vf(1,sum(counts));kinds=set.union(*(set(f)-{1,10,11}for f in fs));assert len(kinds)<=1
 if kinds:
  k=next(iter(kinds));p=[m.m.fields(one(f,k))for f in fs];z=b''
  if k==4:
   lo,le=x.select([x.edge(f,True)for f in p],True);hi,he=x.select([x.edge(f,False)for f in p],False)
   z=m.bf(1 if le else 4,lo)+m.bf(2 if he else 5,hi)+sv(3,sum(signed(one(f,3))for f in p))
   # Encode protobuf fields in ascending number, independent of writer order.
   z=b''.join(v for _,v in sorted(m.raws(z),key=lambda q:q[0]))
  elif k==2:
   z=sv(1,min(signed(one(f,1))for f in p))+sv(2,max(signed(one(f,2))for f in p))+sv(3,sum(signed(one(f,3))for f in p))
  else:raise AssertionError(k)
  stat+=m.bf(k,z)
 stat+=m.vf(10,int(any(one(f,10)for f in fs)))
 disk=[one(f,11)for f in fs]
 if all(d is not None for d in disk):stat+=m.vf(11,sum(disk))
 return stat

def compose(source,out):
 tails=[x.x.tail(p)for p in source];a,b=tails;ar,af,am,k,block=a;br,bf,bm,bk,bb=b;assert af[4]==bf[4] and k==bk and block==bb
 # Java static footer and Postscript bytes must be preserved. Use the existing qualified physical source assembly helpers.
 ta,tb=[java_tail(p.read_bytes())for p in source]
 assert [(n,v)for n,v in m.raws(ta['footer'])if n not in(2,3,6,7)]==[(n,v)for n,v in m.raws(tb['footer'])if n not in(2,3,6,7)]
 assert [(n,v)for n,v in m.raws(ta['ps'])if n not in(1,5)]==[(n,v)for n,v in m.raws(tb['ps'])if n not in(1,5)]
 body=bytearray(b'ORC');stripes=[];metas=[];hashes=[]
 for p,info in zip(source,(ta,tb)):
  raw=p.read_bytes();f=info['fields'];md=m.m.fields(info['meta']);assert len(md[1])==len(f[3])
  for si,st in zip(f[3],md[1]):
   sf=m.m.fields(si);off=one(sf,1);n=sum(m.m.one(sf,i,0)for i in (2,3,4));chunk=raw[off:off+n];assert len(chunk)==n;stripes.append(m.vf(1,len(body))+b''.join(v for i,v in m.raws(si)if i!=1));body.extend(chunk);hashes.append(m.m.sha(chunk));metas.append(m.bf(1,st))
 delta=ta['bodyEnd']-one(af,2);assert delta in(0,3)and tb['bodyEnd']-one(bf,2)==delta
 footer=b''.join(v for n,v in m.raws(ta['footer'])if n not in(2,3,6,7))+m.vf(2,len(body)-delta)+b''.join(m.bf(3,s)for s in stripes)+m.vf(6,one(af,6)+one(bf,6))+b''.join(m.bf(7,merge(pair))for pair in zip(af[7],bf[7]))
 meta=m.store_meta(b''.join(metas),k,block);ft=m.store_meta(footer,k,block);ps=b''.join(v for n,v in m.raws(ta['ps'])if n not in(1,5))+m.vf(1,len(ft))+m.vf(5,len(meta));assert len(ps)<256
 assembled=bytes(body)+meta+ft+ps+bytes([len(ps)]);out.write_bytes(assembled);expected=pa.concat_tables([orc.ORCFile(p).read()for p in source]);assert orc.ORCFile(out).read().equals(expected)
 with out.open('rb')as fd:assert len(pyorc.Reader(fd))==len(expected)
 f=java_tail(assembled)['fields'];assert x.x.stripe_hash(assembled,f)==hashes
 for idx,name in enumerate(expected.column_names,1):
  st=m.m.fields(f[7][idx]);v=[q.encode()for q in expected[name].to_pylist()]if pa.types.is_string(expected[name].type)else None
  if v is not None:
   g=m.m.fields(one(st,4));lo,le=x.edge(g,True);hi,he=x.edge(g,False);assert (lo==min(v)if le else lo<min(v))and(hi==max(v)if he else hi>max(v))
  disks=[one(m.m.fields(z[7][idx]),11)for z in (af,bf)];assert one(st,11)==sum(disks)
 return {'file':out.name,'sha':m.m.sha(assembled),'rows':len(expected),'bytes':len(assembled),'stripeBytes':len(body)-3,'sourceSHA':[m.m.sha(p.read_bytes())for p in source]}

def main(root,jar):
 root=pathlib.Path(root);jar=pathlib.Path(jar);root.mkdir(exist_ok=True);long=root/'long';ties=root/'ties';long.mkdir(exist_ok=True);ties.mkdir(exist_ok=True)
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):y.main(long,jar)
 assert json.loads(buf.getvalue())==json.load(open(base/'4025/out/result.json'))
 buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(ties,jar)
 assert json.loads(buf.getvalue())==json.load(open(base/'4028/out/result.json'))
 cases=[compose([long/'output-0.orc',long/'output-1.orc'],long/'source-only.orc')]
 for case in ('tie','outside','inside'):cases.append(compose([ties/f'{case}-0.orc',ties/f'{case}-1.orc'],ties/f'{case}-source-only.orc'))
 print(json.dumps({'cases':cases},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
