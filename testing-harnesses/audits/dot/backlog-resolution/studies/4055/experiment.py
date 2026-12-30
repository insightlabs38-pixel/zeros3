import pathlib,sys,json,hashlib,subprocess,importlib.util,collections
import pyorc,pyarrow as pa,pyarrow.orc as orc,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('lz44048',base/'4048/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);j=x.j

def main(root,jar):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);jar=pathlib.Path(jar);assert hashlib.sha256(jar.read_bytes()).hexdigest()=='05110c26350d384da0315291b13490a1aa4879d8b80af1d1117fd072d46bdff0';t=pq.read_table(base/'3947/out/observations-derived.parquet').slice(0,50000);names=t.column_names;schema='struct<'+','.join(f'{n}:'+('float'if pa.types.is_float32(t.schema.field(n).type)else 'double')for n in names)+'>';rows=t.to_pylist();data=root/'noaa.json';data.write_text(''.join(json.dumps(v,allow_nan=False,separators=(',',':'))+'\n'for v in rows));cases=[];refusals=[]
 for producer,block in [('pyorc-compression',4096),('pyorc-compression',65536)]:
  p=root/f'{producer}-{block}.orc'
  if producer=='java':
   cmd=['java','-Xmx256m','-jar',str(jar),'--define','orc.compress=LZ4','--define',f'orc.compress.size={block}','--define','orc.buffer.size.enforce=true','--define','orc.stripe.size=262144','--define','orc.row.index.stride=4096','convert','-s',schema,'-o',str(p),str(data)];r=subprocess.run(cmd,capture_output=True,text=True,timeout=120)
   if r.returncode!=0:refusals.append({'producer':producer,'requestedBlock':block,'exit':r.returncode});continue
  else:
   try:
    with p.open('wb')as fd:
     with pyorc.Writer(fd,schema,row_index_stride=4096,compression=pyorc.CompressionKind.LZ4,compression_strategy=pyorc.CompressionStrategy.COMPRESSION,compression_block_size=block,memory_block_size=block,stripe_size=262144)as writer:writer.writerows(tuple(v[n]for n in names)for v in rows)
   except (ValueError,pa.ArrowException,NotImplementedError)as e:refusals.append({'producer':producer,'requestedBlock':block,'error':type(e).__name__});continue
  with p.open('rb')as fd:assert list(pyorc.Reader(fd))==[tuple(v[n]for n in names)for v in rows]
  assert orc.ORCFile(p).read().equals(t);r=j.inspect(p);assert r['compression']==4;raw=p.read_bytes();totals=collections.defaultdict(lambda:[0,0,0,0]);
  for stripe in r['stripes']:
   for k,c,off,n,ch,orig,sha in stripe['streams']:
    plain,nc,no=x.decode(raw[off:off+n],4,r['compressionBlock']);assert nc==ch and no==orig and j.m.sha(plain)==sha;a=totals[k];a[0]+=n;a[1]+=len(plain);a[2]+=ch;a[3]+=orig
  witness=x.x.inspect(p);cases.append({'producer':producer,'requestedBlock':block,'actualBlock':r['compressionBlock'],'bytes':r['bytes'],'sha':r['sha'],'stripes':len(r['stripes']),'streams':{str(k):dict(zip(('physical','decoded','chunks','original'),v))for k,v in sorted(totals.items())},'groupWitness':witness})
 print(json.dumps({'cases':cases,'refusals':refusals,'inputSHA':hashlib.sha256(data.read_bytes()).hexdigest()},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
