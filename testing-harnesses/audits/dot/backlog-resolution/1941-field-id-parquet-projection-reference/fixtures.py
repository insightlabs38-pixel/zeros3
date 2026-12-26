import pathlib,sys,hashlib,json
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);raw=pathlib.Path(sys.argv[2]).read_bytes();lines=raw.decode().splitlines()[2000:6000];d.mkdir(exist_ok=True,parents=True)
def field(n,t,i):return pa.field(n,t,False,metadata={b"PARQUET:field_id":str(i).encode(),b"field-proof":f"identity-{i}".encode()})
rows=[]
for name,fields in [("old",[(99,"descriptive_text_for_today_β",pa.string()),(2,"n",pa.int64()),(1,"old",pa.string())]),("new",[(1,"descriptive_text_for_today_β",pa.string()),(2,"ordinal_today",pa.int64())]),("other",[(2,"counter_of_previous_schema",pa.int64()),(1,"the_previous_longer_name",pa.string()),(3,"dropped",pa.int32())]),("missing",[(99,"descriptive_text_for_today_β",pa.string()),(2,"n",pa.int64())])]:
 sch=pa.schema([field(n,t,i) for i,n,t in fields],metadata={b"campaign":b"field-id-reference"})
 data=[]
 for i,n,t in fields:
  a=lines if i==1 else list(range(len(lines))) if i==2 else ["wrong-id-"+str(k) for k in range(len(lines))] if i==99 else [len(q) for q in lines]
  data.append(pa.array(a,type=t))
 tab=pa.Table.from_arrays(data,schema=sch);p=d/(name+".parquet")
 # Physical row-group and page indexes with explicit known sorting column.
 sortcol=next(j for j,x in enumerate(fields) if x[0]==2)
 pq.write_table(tab,p,compression="zstd",row_group_size=512,write_page_index=True,sorting_columns=[pq.SortingColumn(sortcol,False,False)])
 assert pq.read_table(p).equals(tab,check_metadata=True)
 rows.append(dict(name=name,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,fields=[dict(id=i,name=n) for i,n,_ in fields],missing=name=="missing"))
 print(rows[-1])
(d/"manifest.json").write_text(json.dumps(rows,indent=2)+"\n")
