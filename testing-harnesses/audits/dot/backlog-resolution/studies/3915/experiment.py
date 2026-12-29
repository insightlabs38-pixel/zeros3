"""Producer-validated Parquet signed-int ColumnIndex, exact candidate and target-page projection."""
import sys,pathlib,json,hashlib,bisect,collections
import pyarrow as pa,pyarrow.parquet as pq
from fastparquet import cencoding
from types import SimpleNamespace
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3909'))
from analyze import Guard,footer,select,projected,union,sha,table_sha
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=source.decode().splitlines()[131000:147384]
metrics=[None if i%37==0 else len(x.encode()) for i,x in enumerate(lines)]
def table(order):
 return pa.table({'id':pa.array(order,type=pa.int32()),'metric':pa.array([metrics[i]for i in order],type=pa.int32()),'text':pa.array([lines[i]for i in order])})
predicates=[('tiny',0,3),('narrow',30,32),('wide',100,160),('absent',10000,20000),('null',None,None)]
def pred(v,lo,hi):return v is None if lo is None else v is not None and lo<=v<=hi
def column_index(raw):
 # Narrow compact-Thrift decoder for fixed known ColumnIndex fields only.
 # No general unknown-field skipping; exact bounds and termination.
 pos=0;fields={};last=0
 def take(n):
  nonlocal pos
  assert 0<=n<=len(raw)-pos
  v=raw[pos:pos+n];pos+=n;return v
 def byte():return take(1)[0]
 def var():
  v=0
  for i in range(10):
   b=byte()
   if i==9:assert b<=1
   v|=(b&127)<<(7*i)
   if b<128:
    assert i==0 or b!=0
    return v
  raise ValueError("varint")
 def signedint():
  v=var();return (v>>1)^-(v&1)
 while True:
  h=byte()
  if h==0:break
  typ=h&15;delta=h>>4;fid=last+delta if delta else signedint()
  assert 1<=fid<=8 and fid not in fields;last=fid
  if fid==4:
   assert typ==5;fields[fid]=signedint();assert fields[fid] in (0,1,2)
   continue
  assert typ==9
  x=byte();n=x>>4;elem=x&15
  if n==15:n=var()
  assert n<=len(raw)-pos
  if fid==1:
   assert elem in (1,2);v=list(take(n));assert all(x in (1,2)for x in v);fields[fid]=[x==1 for x in v]
  elif fid in (2,3):
   assert elem==8;fields[fid]=[take(var())for _ in range(n)]
  elif fid in (5,6,7,8):
   assert elem==6;fields[fid]=[signedint()for _ in range(n)]
  else:raise ValueError("unsupported field")
 assert pos==len(raw) and all(i in fields for i in range(1,6))
 return SimpleNamespace(null_pages=fields[1],min_values=fields[2],max_values=fields[3],boundary_order=fields[4],null_counts=fields[5])
def indexes(rd,meta,g,c,statistics=False):
 cc=meta.row_groups[g].columns[c]
 off=rd.read(cc.offset_index_offset,cc.offset_index_length)
 ix=cencoding.ThriftObject.from_buffer(off,'OffsetIndex').page_locations
 nr=meta.row_groups[g].num_rows;assert ix and ix[0].first_row_index==0
 bounds=[p.first_row_index for p in ix]+[nr];assert all(a<b for a,b in zip(bounds,bounds[1:]))
 if not statistics:return bounds,None
 raw=rd.read(cc.column_index_offset,cc.column_index_length)
 ci=column_index(raw)
 assert len(ci.null_pages)==len(ci.min_values)==len(ci.max_values)==len(ci.null_counts)==len(ix)
 return bounds,ci
def signed(b):assert len(b)==4;return int.from_bytes(b,'little',signed=True)
def runs(ids):
 out=[]
 for i in sorted(set(ids)):
  if out and i==out[-1][-1]+1:out[-1].append(i)
  else:out.append([i])
 return out
def read_runs(rd,foot,g,c,bounds,ids):
 values={}
 for run in runs(ids):
  a,b=bounds[run[0]],bounds[run[-1]+1]
  m=cencoding.ThriftObject.from_buffer(foot,'FileMetaData');f,l,d,p,_,_=select(rd,m,g,c,a,b)
  assert (f,l)==(a,b)
  tbl=pq.ParquetFile(pa.BufferReader(projected(m,g,c,f,l,d,p))).read()
  assert tbl.num_rows==b-a
  for j,v in enumerate(tbl.column(0).to_pylist()):values[a+j]=v
 return values
def query(rd,s,rgs,lo,hi):
 foot=footer(rd,s);meta=cencoding.ThriftObject.from_buffer(foot,'FileMetaData')
 result=[];candidate_pages=pred_rows=target_pages=0
 for g in range(rgs):
  b,ci=indexes(rd,meta,g,1,True);keep=[]
  for i in range(len(b)-1):
   if lo is None:eligible=ci.null_counts[i]>0
   elif ci.null_pages[i]:eligible=False
   else:eligible=signed(ci.min_values[i])<=hi and signed(ci.max_values[i])>=lo
   if eligible:keep.append(i)
  candidate_pages+=len(keep);vals=read_runs(rd,foot,g,1,b,keep);pred_rows+=len(vals)
  hit=[i for i,v in sorted(vals.items())if pred(v,lo,hi)]
  if not hit:continue
  targets=[]
  for c in (0,2):
   q,_=indexes(rd,meta,g,c);need={bisect.bisect_right(q,i)-1 for i in hit};target_pages+=len(need)
   targets.append(read_runs(rd,foot,g,c,q,need))
  result.extend((targets[0][i],vals[i],targets[1][i])for i in hit)
 return result,candidate_pages,pred_rows,target_pages
def run(directory):
 report=[];files=[]
 for order in ('source','sorted'):
  ids=list(range(len(lines)))
  if order=='sorted':ids.sort(key=lambda i:(metrics[i] is None,metrics[i] or 0))
  table0=table(ids)
  for dictionary in (False,['text']):
   file=f"{order}-{'dict'if dictionary else 'plain'}.parquet";path=directory/file
   pq.write_table(table0,path,row_group_size=4096,data_page_size=2048,write_batch_size=64,use_dictionary=dictionary,compression='snappy',write_page_index=True,data_page_version='2.0')
   raw=path.read_bytes();stock=pq.ParquetFile(pa.BufferReader(raw));assert stock.read().equals(table0)
   rd=Guard(raw=raw);foot=footer(rd,len(raw));m=cencoding.ThriftObject.from_buffer(foot,'FileMetaData')
   # A one-time semantic admission pass against the independent decoder.
   checked=0
   for g in range(4):
    b,ci=indexes(rd,m,g,1,True);actual=stock.read_row_group(g,columns=['metric']).column(0).to_pylist()
    for i,(a,z) in enumerate(zip(b,b[1:])):
     vals=actual[a:z];nonnull=[x for x in vals if x is not None]
     assert ci.null_counts[i]==len(vals)-len(nonnull) and ci.null_pages[i]==(not nonnull)
     if nonnull:assert signed(ci.min_values[i])==min(nonnull) and signed(ci.max_values[i])==max(nonnull)
     checked+=1
   files.append(dict(file=file,size=len(raw),sha=sha(raw),checked_predicate_pages=checked,admission_ranges=sum(y-x for x,y in union(rd.trace)),admission_metric_bytes=sum(m.row_groups[g].columns[1].meta_data.total_compressed_size for g in range(4))))
   allrows=zip(table0.column('id').to_pylist(),table0.column('metric').to_pylist(),table0.column('text').to_pylist());allrows=list(allrows)
   for label,lo,hi in predicates:
    source=Guard(raw=raw);res,*counts=query(source,len(raw),4,lo,hi)
    parts=[(x,y,raw[x:y])for x,y in union(source.trace)]
    receiver=Guard(parts=parts);res2,*counts2=query(receiver,len(raw),4,lo,hi)
    want=[x for x in allrows if pred(x[1],lo,hi)]
    assert res==res2==want and counts==counts2 and receiver.trace==source.trace
    report.append(dict(file=file,label=label,rows=len(res),candidate_pages=counts[0],pred_rows=counts[1],target_pages=counts[2],source_bytes=sum(y-x for x,y,_ in parts),value_sha=sha(json.dumps(res,separators=(',',':')).encode()),source_ranges=[dict(offset=x,length=y-x,sha=sha(v))for x,y,v in parts]))
 return dict(files=files,results=report)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
