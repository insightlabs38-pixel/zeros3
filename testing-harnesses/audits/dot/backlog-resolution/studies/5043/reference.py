import hashlib,json,pathlib,struct,sys
import duckdb,numpy as np,pyarrow as pa,pyarrow.compute as c,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
con=duckdb.connect()
schema=pa.schema([pa.field('file_path',pa.string(),nullable=False,metadata={b'PARQUET:field_id':b'2147483546'}),pa.field('pos',pa.int64(),nullable=False,metadata={b'PARQUET:field_id':b'2147483545'})])
def run(family,path,queries):
 t=pq.read_table(path)
 for label,sql,fn in queries:
  mask=c.fill_null(fn(t),False)
  arrow=np.flatnonzero(mask.to_numpy(zero_copy_only=False)).astype('<i8')
  rows=con.execute('SELECT file_row_number FROM read_parquet(?,file_row_number=true) WHERE '+sql+' ORDER BY 1',[str(path)]).fetchall()
  duck=np.asarray([r[0] for r in rows],dtype='<i8')
  assert np.array_equal(arrow,duck),(family,label,len(arrow),len(duck))
  src='s3://zeros3-reference-holdout/'+family+'/'+path.name
  vals=pa.Table.from_arrays([pa.array([src]*len(arrow),pa.string()),pa.array(arrow,pa.int64())],schema=schema)
  dest=out/(family+'-'+label+'.parquet');pq.write_table(vals,dest,compression='zstd',row_group_size=1024,data_page_version='1.0',write_page_checksum=True)
  v=pq.read_table(dest);assert v.num_rows==len(arrow) and np.array_equal(v['pos'].to_numpy(),arrow) and set(v['file_path'].to_pylist())<= {src}
  print(json.dumps(dict(kind='actual',family=family,label=label,where=sql,rows=t.num_rows,deleted=len(arrow),source_file=path.name,source_sha=hashlib.sha256(path.read_bytes()).hexdigest(),pos_sha=hashlib.sha256(arrow.tobytes()).hexdigest(),file_path=src,delete_file=dest.name,delete_sha=hashlib.sha256(dest.read_bytes()).hexdigest(),wire=dest.stat().st_size,duckdb=duckdb.__version__,arrow=pa.__version__),sort_keys=True),flush=True)
def col(t,k):return t[k]
def between(t,k,a,b):return c.and_kleene(c.greater_equal(col(t,k),a),c.less_equal(col(t,k),b))
def isin(t,k,vs):return c.is_in(col(t,k),value_set=pa.array(vs,type=col(t,k).type))
run('owid',root/'owid-zstd.parquet',[
 ('null-or-range',"(continent IS NULL) OR (new_cases > 1000 AND new_deaths IS NOT NULL)",lambda t:c.or_kleene(c.is_null(col(t,'continent')),c.and_kleene(c.greater(col(t,'new_cases'),1000),c.is_valid(col(t,'new_deaths'))))),
 ('country-in',"iso_code IN ('AFG','ALB','DZA')",lambda t:isin(t,'iso_code',['AFG','ALB','DZA'])),
 ('between',"new_cases BETWEEN 0 AND 10",lambda t:between(t,'new_cases',0,10)),
 ('not-in',"new_cases NOT IN (0,1,2)",lambda t:c.and_kleene(c.is_valid(col(t,'new_cases')),c.invert(isin(t,'new_cases',[0.,1.,2.])))),
 ('fraction',"reproduction_rate > 0.1",lambda t:c.greater(col(t,'reproduction_rate'),0.1)),
 ('null',"positive_rate IS NULL",lambda t:c.is_null(col(t,'positive_rate')))
])
run('go',root/'go-zstd.parquet',[
 ('range',"bytes BETWEEN 100 AND 1024",lambda t:between(t,'bytes',100,1024)),
 ('boolean-and',"todo = true AND lines >= 100",lambda t:c.and_kleene(col(t,'todo'),c.greater_equal(col(t,'lines'),100))),
 ('null',"first_line IS NULL",lambda t:c.is_null(col(t,'first_line'))),
 ('string-range',"path >= 'archive/' AND path < 'bytes/'",lambda t:c.and_kleene(c.greater_equal(col(t,'path'),'archive/'),c.less(col(t,'path'),'bytes/'))),
 ('not-equal',"lines != 0",lambda t:c.not_equal(col(t,'lines'),0))
])
# Explicit controlled IEEE ambiguity reference, not conflated with the real dataset.
v=[None,float('nan'),-float('inf'),-0.0,0.0,np.nextafter(0.1,-np.inf),0.1,np.nextafter(0.1,np.inf),float('inf')]
t=pa.table({'x':pa.array(v,pa.float64())});p=out/'ieee-control.parquet';pq.write_table(t,p,compression='zstd')
for sql,expr in [('x > 0.1',c.greater(t['x'],0.1)),('x = 0.1',c.equal(t['x'],0.1)),('x != 0.1',c.not_equal(t['x'],0.1)),('x IS NULL',c.is_null(t['x']))]:
 a=np.flatnonzero(c.fill_null(expr,False).to_numpy()).tolist()
 d=[x[0] for x in con.execute('SELECT file_row_number FROM read_parquet(?,file_row_number=true) WHERE '+sql+' ORDER BY 1',[str(p)]).fetchall()]
 print(json.dumps(dict(kind='ieee_control',where=sql,arrow=a,duckdb=d,agrees=a==d,source_sha=hashlib.sha256(p.read_bytes()).hexdigest()),sort_keys=True),flush=True)
