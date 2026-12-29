import importlib.util,sys,pathlib,json
import pyarrow as pa,pyarrow.orc as orc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('mixed3999',base/'3999/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def main(out):
 t,digest=m.table();out.mkdir(parents=True,exist_ok=True);files=[]
 schema='struct<path:string,size:bigint,sha:binary,extension:string,test:boolean,firstLineSizes:array<int>,stats:struct<lines:bigint,zero:bigint>>'
 rows=[(r['path'],r['size'],r['sha'],r['extension'],r['test'],r['firstLineSizes'],(r['stats']['lines'],r['stats']['zero'])) for r in t.to_pylist()]
 for stride in (0,1024):
  for codec in ('uncompressed','zstd'):
   p=out/f'{stride}-{codec}.orc'
   if stride==0:
    with open(p,'wb')as f:
     with pyorc.Writer(f,schema,stripe_size=131072,batch_size=512,row_index_stride=0,compression=pyorc.CompressionKind.NONE if codec=='uncompressed'else pyorc.CompressionKind.ZSTD,compression_block_size=65536,dict_key_size_threshold=1.0)as w:w.writerows(rows)
    with open(p,'rb')as f:
     r=pyorc.Reader(f);assert r.row_index_stride==0 and list(r)==rows
   else:
    orc.write_table(t,p,stripe_size=131072,batch_size=512,compression=codec,row_index_stride=stride,dictionary_key_size_threshold=1.0,compression_block_size=65536)
   r=m.inspect(p,t);assert r['rowIndexStride']==stride
   assert all((z['index']==0) if stride==0 else (z['index']>0) for z in r['stripes'])
   r.update({'stride':stride,'codec':codec,'file':p.name,'writer':'pyorc'if stride==0 else 'pyarrow'});files.append(r)
 print(json.dumps({'pyarrow':pa.__version__,'pyorc':pyorc.__version__,'rows':len(t),'sourceManifest':digest,'files':files},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
