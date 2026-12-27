from pathlib import Path
import json,hashlib,collections,math,pyarrow.parquet as pq
p=Path(__file__).parent;cat=json.loads((p/'refs.json').read_text())['refs'];meta=json.loads(cat['air/.zarray']);grid=[math.ceil(x/y) for x,y in zip(meta['shape'],meta['chunks'])];num=math.prod(grid);results=[]
for root in sorted(p.glob('parquet-*')):
 md=json.loads((root/'.zmetadata').read_text());n=md['record_size'];assert md['metadata']['air/.zarray']==meta
 seen=set();pad=0;cols=collections.defaultdict(set)
 for f in sorted((root/'air').glob('refs.*.parq')):
  part=int(f.name.split('.')[1]);pf=pq.ParquetFile(f);table=pf.read();assert len(table)==n
  for g in range(pf.metadata.num_row_groups):
   rg=pf.metadata.row_group(g)
   for j in range(rg.num_columns):
    c=rg.column(j);cols[c.path_in_schema].add((c.compression,tuple(c.encodings)))
  for i,row in enumerate(table.to_pylist()):
   k=part*n+i
   if k>=num:
    assert row['path'] is None and row['raw'] is None and row['offset']==0 and row['size']==0,(root,k,row)
    pad+=1;continue
   assert k not in seen;seen.add(k);tmp=k;coord=[]
   for w in reversed(grid):coord.append(tmp%w);tmp//=w
   assert tmp==0;key='air/'+'.'.join(map(str,reversed(coord)));ref=cat[key]
   assert row['raw'] is None and [row['path'],row['offset'],row['size']]==ref,(root,key,row,ref)
 assert len(seen)==num
 r={'store':root.name,'record_size':n,'exact_real_rows':len(seen),'padding_rows':pad,'column_codec_encodings':{k:sorted(v) for k,v in cols.items()},'file_sha256':{str(f.relative_to(root)):hashlib.sha256(f.read_bytes()).hexdigest() for f in sorted(root.rglob('*')) if f.is_file()}}
 results.append(r);print(root.name,'exact physical producer refs',len(seen),'padding',pad,'column codecs',r['column_codec_encodings'])
(p/'row-verification.json').write_text(json.dumps(results,indent=2)+'\n')
