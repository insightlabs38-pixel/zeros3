import json,pathlib,sys,importlib.util
import pyarrow.parquet as pq,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('orc3996',base/'3996/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
t=pq.read_table(base/'3947/out/observations-derived.parquet');rows=[]
for n in (60000,90000,len(t)):
 for codec in ('uncompressed','zstd'):
  for target in (262144,1048576):
   name=f'{codec}-{target}-{n}.orc';p=root/name;part=t.slice(0,n)
   orc.write_table(part,p,stripe_size=target,compression=codec,compression_block_size=65536,row_index_stride=4096,batch_size=1024)
   x=m.inspect(p,part)
   stripes=[];streams=[];project=[]
   for s in x['stripes']:
    stripes.extend([s['offset'],s['offset']+s['index']+s['data']+s['footer']])
    for k,c,off,l,*_ in s['streams']:
     if k<6 and l:streams.append([off,l])
     if k<6 and c==1 and l:project.append([off,l])
   rows.append({'file':name,'bytes':x['bytes'],'sha':x['sha'],'codec':codec,'target':target,'rows':n,'stripes':len(x['stripes']),'stripeCuts':stripes,'streamSpans':streams,'projectionSpans':project})
print(json.dumps(rows,sort_keys=True,separators=(',',':')))
