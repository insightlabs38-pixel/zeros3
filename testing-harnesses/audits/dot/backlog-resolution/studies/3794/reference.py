"""Actual Arrow wide physical chunk geometry and sidecar selection model."""
import pathlib,sys,json,hashlib,struct,zlib,random
import pyarrow.parquet as pq
pins=json.load(open(sys.argv[1]));sha=lambda b:hashlib.sha256(b).hexdigest()
out=[]
for x in pins:
 path=pathlib.Path(x['path']);raw=path.read_bytes();assert sha(raw)==x['sha']
 pf=pq.ParquetFile(path);m=pf.metadata;footer=m.serialized_size
 rows=[]
 for g in range(m.num_row_groups):
  rg=m.row_group(g)
  for col in range(rg.num_columns):
   c=rg.column(col);start=min(p for p in (c.dictionary_page_offset,c.data_page_offset)if p is not None and p>=0);end=start+c.total_compressed_size
   assert 4<=start<end<=len(raw)-footer-8
   rows.append((g,col,start,end))
 # Exact source physical byte coverage checked but page decoding is not done
 # by this directory. Actual Arrow selected row groups used as semantic oracle.
 byoff=sorted(rows,key=lambda r:r[2]);assert all(a[3]<=b[2]for a,b in zip(byoff,byoff[1:]))
 specs=[]
 n=m.num_row_groups;cols=m.num_columns
 for g in (0,n//4,n//2,3*n//4,n-1):
  specs.append((g,tuple(range(cols))))
  specs.append((g,(0,cols//4,cols//2,cols-1)))
  rng=random.Random(g+3794);specs.append((g,tuple(sorted(rng.sample(range(cols),min(8,cols))))))
 allvalues=pf.read()
 for g,columns in specs:
  names=[m.schema.column(c).name for c in columns]
  table=pf.read_row_group(g,columns=names);beg=sum(m.row_group(i).num_rows for i in range(g))
  assert table.equals(allvalues.select(names).slice(beg,m.row_group(g).num_rows))
 # Sidecar uses exact absolute physical offsets, raw wire segments compressed
 # with stdlib zlib. Root index charge explicit position/count/length/hash.
 for scheme,width in [('fixed32',32),('fixed128',128),('rowgroup',cols),('fixed1024',1024)]:
  groups=[rows[i:i+width]for i in range(0,len(rows),width)]
  wires=[];where={}
  for gi,q in enumerate(groups):
   packed=b''.join(struct.pack('<IIQQ',*r)for r in q);w=zlib.compress(packed,3);assert [struct.unpack_from('<IIQQ',zlib.decompress(w),i*24)for i in range(len(q))]==q
   wires.append(w)
   for r in q:where[r[:2]]=gi
  index=64+64*len(wires) # full source SHA, exact lengths plus per-segment index
  queries=[]
  for g,columns in specs:
   chosen={where[g,c]for c in columns}
   data=sum(rows[g*cols+c][3]-rows[g*cols+c][2]for c in columns)
   directory=sum(len(wires[i])for i in chosen)
   queries.append(dict(group=g,cols=len(columns),segments=len(chosen),metadata=directory,data=data))
  out.append(dict(name=x['name'],scheme=scheme,source=len(raw),footer=footer,index=index,sidecar=index+sum(map(len,wires)),queries=queries))
print(json.dumps(out,sort_keys=True,separators=(',',':')))
