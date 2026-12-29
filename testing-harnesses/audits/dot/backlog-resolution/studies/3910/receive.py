"""Independent Parquet page projection receiver, no source file available."""
import sys,pathlib,json,pyarrow as pa,pyarrow.parquet as pq
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3909'))
from analyze import Guard,footer,select,projected,sha,table_sha,cencoding
pins={p['file']:p for p in json.load(open(sys.argv[1]))}
cases=json.load(open(sys.argv[2]));directory=pathlib.Path(sys.argv[3])
report=[]
for i,c in enumerate(cases):
 parts=[]
 for j,r in enumerate(c['source_ranges']):
  v=(directory/f'{i}-{j}.bin').read_bytes();assert len(v)==r['length'] and sha(v)==r['sha']
  parts.append((r['offset'],r['offset']+r['length'],v))
 guard=Guard(parts=parts);fraw=footer(guard,pins[c['file']]['size']);arr=[];names=[]
 for col in c['columns']:
  m=cencoding.ThriftObject.from_buffer(fraw,'FileMetaData');name=m.schema[col+1].name.decode('utf-8');names.append(name)
  first,last,d,pages,_,_=select(guard,m,c['group'],col,c['start'],c['start']+c['rows'])
  container=projected(m,c['group'],col,first,last,d,pages)
  v=pq.ParquetFile(pa.BufferReader(container)).read().column(0).slice(c['start']-first,c['rows'])
  assert len(v)==c['rows'];arr.append(v)
 value=table_sha(pa.table(arr,names=names));assert value==c['value_sha']
 report.append(dict(case=i,file=c['file'],value_sha=value,source_bytes=sum(y-x for x,y,_ in parts),logical_reads=sum(y-x for x,y in guard.trace)))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
