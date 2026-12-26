import pathlib,pyarrow.parquet as pq,json
p=pathlib.Path(__file__).parent/"data/lists-control.parquet";b=p.read_bytes();f=pq.ParquetFile(p)
def varint(i):
 a=s=0
 while True:
  x=b[i];i+=1;a|=(x&127)<<s
  if x<128:return a,i
  s+=7
def zig(x):return (x>>1)^-(x&1)
def value(t,i):
 if t in (1,2):return t==1,i
 if t==3:return b[i],i+1
 if t in (4,5,6):x,i=varint(i);return zig(x),i
 if t==7:return b[i:i+8].hex(),i+8
 if t==8:n,i=varint(i);return b[i:i+n].hex(),i+n
 if t==12:return fields(i)
 if t in (9,10):
  h=b[i];i+=1;n=h>>4;t=h&15
  if n==15:n,i=varint(i)
  a=[]
  for j in range(n):v,i=value(t,i);a.append(v)
  return a,i
 if t==11:
  n,i=varint(i);a=[]
  if n:
   h=b[i];i+=1
   for j in range(n):
    k,i=value(h>>4,i);v,i=value(h&15,i);a.append([k,v])
  return a,i
 raise ValueError(t)
def fields(i):
 last=0;out={}
 while True:
  h=b[i];i+=1
  if h==0:return out,i
  t=h&15;delta=h>>4
  if delta:last+=delta
  else:x,i=varint(i);last=zig(x)
  v,i=value(t,i);out[last]=v
rows=[]
for j in range(f.num_row_groups):
 c=f.metadata.row_group(j).column(0);off=c.dictionary_page_offset or c.data_page_offset;end=off+c.total_compressed_size
 while off<end:
  h,i=fields(off)
  if h[1]==3:
   q=h[8];rows.append(dict(group=j,offset=off,uncomp=h[2],comp=h[3],values=q[1],nulls=q[2],rows=q[3],def_len=q[5],rep_len=q[6],is_comp=q.get(7,True)))
  off=i+h[3]
 assert off==end
print(json.dumps(rows,indent=2))
