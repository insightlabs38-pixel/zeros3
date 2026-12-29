import pathlib,sys,json,hashlib,importlib.util
import pyarrow as pa,pyarrow.parquet as pq,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('orc3996',base/'3996/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def main(root):
 root=pathlib.Path(root);src=pq.read_table(base/'3947/out/observations-derived.parquet')
 rows=[];files=[]
 rec=json.load(open(base/'3996/out/result.json'))
 for f in rec['files']:
  name=f"{f['stripeTarget']}-{f['codec']}.orc"
  assert m.sha((root/name).read_bytes())==f['sha'];files.append((name,src,f,4096))
 t=src.slice(0,8192);names=t.column_names;schema='struct<'+','.join(f'{n}:'+('float'if pa.types.is_float32(t.schema.field(n).type)else 'double')for n in names)+'>'
 values=[tuple(v[n]for n in names)for v in t.to_pylist()]
 for codec,k in [('uncompressed',pyorc.CompressionKind.NONE),('zstd',pyorc.CompressionKind.ZSTD)]:
  name=f'noindex-{codec}.orc';p=root/name
  with open(p,'wb')as f:
   with pyorc.Writer(f,schema,row_index_stride=0,compression=k,compression_block_size=65536)as w:w.writerows(values)
  with open(p,'rb')as f:rr=pyorc.Reader(f);assert rr.row_index_stride==0 and list(rr)==values
  f=m.inspect(p,t);files.append((name,t,f,0))
 for name,t,f,stride in files:
  offs=[0]
  for st in f['stripes']:offs.append(offs[-1]+st['rows'])
  chosen=set()
  for j in {0,len(f['stripes'])//2,len(f['stripes'])-1}:
   nr=f['stripes'][j]['rows'];ng=1 if stride==0 else (nr+stride-1)//stride
   for c in range(8):
    for g in {0,ng//2,ng-1}:chosen.add((j,c,g))
  for j,st in enumerate(f['stripes']):
   for c in range(8):
    if t.column(c).slice(offs[j],st['rows']).null_count==st['rows']:chosen.add((j,c,0));break
  cases=[]
  for j,c,g in sorted(chosen):
   nr=f['stripes'][j]['rows'];first=g*(stride or nr);n=min(stride or nr,nr-first);a=t.column(c).slice(offs[j]+first,n).combine_chunks()
   width=4 if pa.types.is_float32(a.type)else 8;raw=memoryview(a.buffers()[1]);valid=a.is_valid().to_pylist();bits=bytearray((n+7)//8);values=bytearray()
   for i,v in enumerate(valid):
    if v:bits[i//8]|=1<<(7-i%8);values.extend(raw[(a.offset+i)*width:(a.offset+i+1)*width])
   cases.append({'stripe':j,'column':c+1,'group':g,'first':first,'rows':n,'width':width,'nonNull':len(values)//width,'sha':m.sha(bytes(bits)+bytes(values))})
  rows.append({'file':name,'sha':f['sha'],'bytes':f['bytes'],'codec':f['compression'],'stride':stride,'cases':cases})
 print(json.dumps({'files':rows},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
