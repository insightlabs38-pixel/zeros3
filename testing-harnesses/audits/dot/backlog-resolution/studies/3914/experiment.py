"""Actual flat and nested Parquet V1/V2 selected range semantics."""
import pathlib,sys,json,re,hashlib,struct
import pyarrow as pa,pyarrow.parquet as pq
from fastparquet import cencoding
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3909'))
from analyze import Guard,footer,select,union,table_sha,sha
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=source.decode().splitlines()[185000:193192]
nested=[]
for i,line in enumerate(lines):
 tokens=re.findall(r'\w+|[^\w\s]',line)
 if i%17==0:nested.append(None)
 elif i%13==0:nested.append([])
 else:nested.append([None if (i+j)%19==0 else v for j,v in enumerate(tokens)])
tab=pa.table({'tokens':pa.array(nested,type=pa.list_(pa.string())),'label':pa.array([None if i%11==0 else l for i,l in enumerate(lines)],type=pa.string())})
def produce(directory):
 pins=[]
 for version in ('1.0','2.0'):
  for dictionary in (False,True):
   path=directory/f'list-{version}-{int(dictionary)}.parquet'
   pq.write_table(tab,path,row_group_size=4096,data_page_size=2048,write_batch_size=64,use_dictionary=dictionary,compression='snappy',write_page_index=True,data_page_version=version,version='2.6')
   p=pq.ParquetFile(path);assert p.read().equals(tab)
   raw=path.read_bytes();pins.append(dict(file=path.name,version=version,dictionary=dictionary,size=len(raw),sha=sha(raw)))
 return pins
def project(meta,g,c,first,last,dictionary,pages):
 rg=meta.row_groups[g];cc=rg.columns[c];cm=cc.meta_data
 paths=[x.decode() if isinstance(x,bytes)else x for x in cm.path_in_schema]
 # This reference accepts exactly the fixture's one-leaf LIST branch or scalar.
 schema=meta.schema;root=schema[0]
 if paths==['tokens','list','element']:
  branch=schema[1:4];assert [x.name.decode() for x in branch]==paths and branch[0].num_children==1 and branch[1].num_children==1
 elif paths==['label']:
  branch=[schema[4]];assert branch[0].name.decode()=='label'
 else:raise ValueError('unsupported branch')
 body=bytearray(b'PAR1');unc=values=rows=0;versions=set()
 def add(blob,dict_page=False):
  nonlocal unc,values,rows
  h=cencoding.ThriftObject.from_buffer(blob,'PageHeader');hb=h.to_bytes()
  assert blob.startswith(hb) and len(blob)==len(hb)+h.compressed_page_size
  if dict_page:assert h.type==2
  else:
   versions.add(h.type)
   if h.type==3:
    d=h.data_page_header_v2;values+=d.num_values;rows+=d.num_rows
   elif h.type==0:values+=h.data_page_header.num_values
   else:raise ValueError('unsupported page type')
  unc+=len(hb)+h.uncompressed_page_size;body.extend(blob)
 if dictionary is not None:add(dictionary,True)
 dataoff=len(body)
 for page in pages:add(page)
 assert len(versions)==1 and values>=last-first
 if versions=={3}:assert rows==last-first
 cm.dictionary_page_offset=4 if dictionary is not None else None;cm.data_page_offset=dataoff;cm.num_values=values;cm.total_compressed_size=len(body)-4;cm.total_uncompressed_size=unc;cm.statistics=None;cm.encoding_stats=None;cm.bloom_filter_offset=None;cm.index_page_offset=None
 for field_id in (15,16,17):
  if cm.get(field_id) is not None:del cm[field_id]
 cc.file_offset=4;cc.column_index_offset=None;cc.column_index_length=None;cc.offset_index_offset=None;cc.offset_index_length=None
 rg.columns=[cc];rg.num_rows=last-first;rg.total_byte_size=unc;rg.total_compressed_size=len(body)-4;rg.file_offset=4;rg.ordinal=0;rg.sorting_columns=None
 root.num_children=1;meta.schema=[root,*branch];meta.row_groups=[rg];meta.num_rows=last-first;meta.key_value_metadata=None
 if meta.column_orders is not None:meta.column_orders=[meta.column_orders[c]]
 foot=meta.to_bytes();body.extend(foot);body.extend(struct.pack('<I',len(foot)));body.extend(b'PAR1')
 return bytes(body),values
def run(directory):
 pins=produce(directory);results=[]
 for pin in pins:
  raw=(directory/pin['file']).read_bytes();assert sha(raw)==pin['sha'];stock=pq.ParquetFile(pa.BufferReader(raw))
  for g in range(2):
   for a,n in ((0,11),(13,83),(500,64),(2040,128),(4096-127,127)):
    for c in (0,1):
     src=Guard(raw=raw);foot=footer(src,len(raw));m=cencoding.ThriftObject.from_buffer(foot,'FileMetaData')
     f,l,d,p,ix,full=select(src,m,g,c,a,a+n)
     parts=[(x,y,raw[x:y])for x,y in union(src.trace)]
     guard=Guard(parts=parts);fraw=footer(guard,len(raw));m=cencoding.ThriftObject.from_buffer(fraw,'FileMetaData')
     f2,l2,d2,p2,_,_=select(guard,m,g,c,a,a+n);assert (f,l,d,p)==(f2,l2,d2,p2)
     data,values=project(m,g,c,f,l,d,p)
     decoded=pq.ParquetFile(pa.BufferReader(data)).read().slice(a-f,n)
     expected=stock.read_row_group(g,columns=['tokens' if c==0 else 'label']).slice(a,n)
     assert decoded.equals(expected),(pin['file'],g,a,c,decoded.schema,expected.schema)
     assert guard.trace==src.trace
     results.append(dict(file=pin['file'],group=g,start=a,rows=n,col=c,projected_rows=l-f,encoded_values=values,value_sha=table_sha(decoded),selected_data=sum(map(len,p))+(0 if d is None else len(d)),full_chunks=full,source_bytes=sum(y-x for x,y,_ in parts),source_ranges=[dict(offset=x,length=y-x,sha=sha(v))for x,y,v in parts]))
 return dict(pins=pins,results=results)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
