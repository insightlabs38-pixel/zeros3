import pathlib,sys,json,hashlib,subprocess,importlib.util
import pyorc,pyarrow as pa,pyarrow.orc as orc,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('lz44048',base/'4048/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def main(root,jar):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);jar=pathlib.Path(jar);assert hashlib.sha256(jar.read_bytes()).hexdigest()=='05110c26350d384da0315291b13490a1aa4879d8b80af1d1117fd072d46bdff0';t=pq.read_table(base/'3947/out/observations-derived.parquet').slice(0,50000);names=t.column_names;schema='struct<'+','.join(f'{n}:'+('float'if pa.types.is_float32(t.schema.field(n).type)else 'double')for n in names)+'>';rows=t.to_pylist();data=root/'noaa.json';data.write_text(''.join(json.dumps(v,allow_nan=False,separators=(',',':'))+'\n'for v in rows));cases=[];refusals=[]
 for stride in (0,4096):
  p=root/f'java-{stride}-lz4.orc';cmd=['java','-Xmx256m','-jar',str(jar),'--define','orc.compress=LZ4','--define','orc.compress.size=65536','--define','orc.stripe.size=262144','--define',f'orc.row.index.stride={stride}','convert','-s',schema,'-o',str(p),str(data)];r=subprocess.run(cmd,capture_output=True,text=True,timeout=120)
  if r.returncode!=0:refusals.append({'stride':stride,'exit':r.returncode,'stderr':r.stderr[-300:]});continue
  with p.open('rb')as fd:rr=pyorc.Reader(fd);assert rr.row_index_stride==stride;actual=list(rr);assert actual==[tuple(v[n]for n in names)for v in rows]
  assert orc.ORCFile(p).read().equals(t);got=x.x.inspect(p);assert got['codec']==4 and got['writer']=='ORC_JAVA_WRITER';cases.append(got)
 print(json.dumps({'files':cases,'producerRefusals':refusals,'decoderGeometry':x.stats,'inputSHA':hashlib.sha256(data.read_bytes()).hexdigest()},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
