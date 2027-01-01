from pathlib import Path
import json,hashlib,sys,gzip,struct
import pyarrow as pa,pyarrow.parquet as pq
r=Path(__file__).resolve().parents[2];src=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
def h(b):return hashlib.sha256(b).hexdigest()
def wire(path,tab,codec,group):
 pq.write_table(tab,path,use_dictionary=True,compression=codec,row_group_size=group,write_page_checksum=True,data_page_version='1.0')
def selection_digest(path,cols):
 b=path.read_bytes();p=pq.ParquetFile(path);d=[]
 for g in range(p.num_row_groups):
  q=p.metadata.row_group(g)
  for i in range(q.num_columns):
   c=q.column(i)
   if c.path_in_schema not in cols:continue
   start=min(x for x in (c.dictionary_page_offset,c.data_page_offset) if x is not None and x>=4)
   end=start+c.total_compressed_size;assert 4<=start<=end<=len(b)-8
   d.append(dict(group=g,column=c.path_in_schema,rows=q.num_rows,codec=c.compression,bytes=end-start,physical_sha=h(b[start:end])))
 schema=p.schema_arrow
 return h(json.dumps(dict(columns=[str(schema.field(x)) for x in cols],chunks=d),sort_keys=True).encode()),sum(x['bytes'] for x in d)
def rotate(t,col):
 a=t[col].combine_chunks();idx=t.schema.get_field_index(col)
 return t.set_column(idx,t.schema.field(idx),pa.concat_arrays([a.slice(1),a.slice(0,1)]))
for family,cols,other,sel,group in [('owid',['iso_code','new_cases'],'positive_rate','new_cases',8192),('go',['path','bytes'],'first_line','bytes',1024)]:
 orig=pq.read_table(src/(family+'-zstd.parquet')).combine_chunks()
 for codec in ('zstd','snappy'):
  rows={}
  for label,t in [('base',orig),('unselected-change',rotate(orig,other)),('selected-change',rotate(orig,sel))]:
   p=out/f'{family}-{codec}-{label}.parquet';wire(p,t,codec,group)
   projected=pq.read_table(p,columns=cols).combine_chunks()
   control=out/f'{family}-{codec}-{label}-projected.parquet';wire(control,projected,codec,group)
   re=pq.read_table(control).combine_chunks()
   assert re.equals(projected),label
   proof,span=selection_digest(p,cols)
   recipe=h(json.dumps(dict(op='parquet-project-reference',version=1,columns=cols,group='all',codec=codec),sort_keys=True).encode())
   full=h(p.read_bytes())
   rows[label]=dict(family=family,codec=codec,label=label,source_sha=full,physical_input_recipe_key=h((full+recipe).encode()),projected_span_proof=proof,projected_bytes=control.stat().st_size,source_bytes=p.stat().st_size,selected_span_bytes=span,external_projected_sha=h(control.read_bytes()),logical_rows=projected.num_rows)
  a,b,c=rows.values()
  assert a['source_sha']!=b['source_sha'] and a['source_sha']!=c['source_sha']
  assert a['projected_span_proof']==b['projected_span_proof'] and a['external_projected_sha']==b['external_projected_sha']
  assert a['projected_span_proof']!=c['projected_span_proof'] and a['external_projected_sha']!=c['external_projected_sha']
  for x in rows.values():print(json.dumps(x,sort_keys=True))
# JSON lines reference: actual source records across different true SQLite/PyPI
# generations. Key-only projection intentionally ignores changed values; distinguish
# identical row position versus stable key join, and preserve duplicate detection.
def records(path):
 rows={}
 with gzip.open(path,'rt',encoding='utf-8') as f:
  for line in f:
   x=json.loads(line);k=x['Key'] if 'Key' in x else x['key'];v=x.get('Value',x.get('value'))
   assert k not in rows;rows[k]=v
 return rows
base=records(r/'fixtures/sqlite5003/base.jsonl.gz')
settled=records(r/'fixtures/sqlite5003/settled.jsonl.gz')
changed=sum(base[k]!=settled[k] for k in base.keys()&settled.keys())
print(json.dumps(dict(kind='json-key-projection',base_keys=len(base),settled_keys=len(settled),keys_shared=len(base.keys()&settled.keys()),same_key_changed_values=changed,stable_key_output_bytes=sum(len(json.dumps({'key':k},separators=(',',':')).encode())+1 for k in sorted(base.keys()&settled.keys())),reference_only=True),sort_keys=True))
