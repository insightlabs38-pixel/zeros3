import importlib.util,sys,pathlib,json,hashlib
import pyarrow as pa,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('orc3996',base/'3996/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
root=pathlib.Path('/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src')
def table():
 files=sorted(p for p in root.rglob('*')if p.is_file() and p.suffix in ('.go','.s'))[:1600]
 names=[];sizes=[];hashes=[];suffix=[];test=[];prefix=[];stats=[]
 for p in files:
  data=p.read_bytes();name=p.relative_to(root).as_posix();names.append(name);sizes.append(len(data));hashes.append(hashlib.sha256(data).digest());suffix.append(p.suffix);test.append(name.endswith('_test.go'))
  lines=data.splitlines();prefix.append([len(x) for x in lines[:3]] if lines else None)
  stats.append({'lines':len(lines),'zero':data.count(0)})
 t=pa.table({'path':pa.array(names,pa.string()),'size':pa.array(sizes,pa.int64()),'sha':pa.array(hashes,pa.binary()),'extension':pa.array(suffix,pa.string()),'test':pa.array(test,pa.bool_()),'firstLineSizes':pa.array(prefix,pa.list_(pa.int32())),'stats':pa.array(stats,pa.struct([('lines',pa.int64()),('zero',pa.int64())]))})
 digest=hashlib.sha256()
 for name,n,h in zip(names,sizes,hashes):digest.update(name.encode()+b'\0'+n.to_bytes(8,'little')+h)
 return t,digest.hexdigest()
def inspect(p,t):
 b=p.read_bytes();assert b[:3]==b'ORC';psstart=len(b)-1-b[-1];ps=m.fields(b[psstart:-1]);fl=m.one(ps,1);ml=m.one(ps,5,0);kind=m.one(ps,2,0);block=m.one(ps,3,0)
 fstart=psstart-fl;f=m.fields(m.decode(b[fstart:psstart],kind,block)[0]);assert m.one(f,6)==len(t)
 types=len(f[4]);reader=orc.ORCFile(p);assert reader.read().equals(t) and reader.nstripes==len(f[3]);rows=0;end=3;out=[]
 for j,z in enumerate(f[3]):
  s=m.fields(z);off=m.one(s,1);il=m.one(s,2,0);dl=m.one(s,3,0);sl=m.one(s,4);nr=m.one(s,5)
  assert off>=end and off+il+dl+sl<=fstart-ml
  sf=m.fields(m.decode(b[off+il+dl:off+il+dl+sl],kind,block)[0]);assert types==len(sf[2])
  pos=off;streams=[]
  for v in sf[1]:
   a=m.fields(v);k=m.one(a,1,0);col=m.one(a,2,0);ln=m.one(a,3,0);assert col<types and pos+ln<=off+il+dl
   if k>=6:assert pos+ln<=off+il
   else:assert pos>=off+il
   raw,nc,no=m.decode(b[pos:pos+ln],kind,block);streams.append([k,col,pos,ln,nc,no,m.sha(raw)]);pos+=ln
  assert pos==off+il+dl
  assert pa.Table.from_batches([reader.read_stripe(j)]).equals(t.slice(rows,nr))
  rows+=nr;end=off+il+dl+sl
  out.append({'offset':off,'index':il,'data':dl,'footer':sl,'rows':nr,'streams':streams})
 assert rows==len(t)
 return {'sha':m.sha(b),'bytes':len(b),'compression':kind,'compressionBlock':block,'footerBytes':fl,'metadataBytes':ml,'postscriptBytes':len(b)-psstart,'types':types,'stripes':out,'rowIndexStride':m.one(f,8,0)}
def main(out):
 t,digest=table();out.mkdir(parents=True,exist_ok=True);files=[]
 for stride in (0,512):
  for codec in ('uncompressed','zstd'):
   p=out/f'{stride}-{codec}.orc';orc.write_table(t,p,stripe_size=131072,batch_size=512,compression=codec,row_index_stride=stride,dictionary_key_size_threshold=1.0,compression_block_size=32768)
   r=inspect(p,t);r.update({'stride':stride,'codec':codec,'file':p.name});files.append(r)
 print(json.dumps({'pyarrow':pa.__version__,'rows':len(t),'sourceManifest':digest,'files':files},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
