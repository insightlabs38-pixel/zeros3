"""Actual DuckDB v2.0.1 old/latest storage profiles with physical row-group metadata."""
import pathlib,sys,duckdb,json,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';lines=owner.decode().splitlines()
rows=[]
for version,bs,rg in [('v1.5.0',65536,8192),('v2.0.0',65536,8192),('v2.0.0',262144,16384)]:
 label=version+'-'+str(bs)+'-'+str(rg);p=root/(label+'.duckdb');c=duckdb.connect();c.execute("SET threads=1");c.execute(f"ATTACH '{p}' AS d (STORAGE_VERSION '{version}', BLOCK_SIZE {bs}, ROW_GROUP_SIZE {rg})")
 c.execute("CREATE TABLE d.fact AS SELECT i::BIGINT AS id, (i//64)::INTEGER AS group_id, CASE WHEN i%17=0 THEN NULL ELSE (i*0.125)::DOUBLE END AS value, CASE WHEN i%11=0 THEN NULL ELSE ('region-'||(i%13)::VARCHAR) END AS label, (i%307)::DECIMAL(12,2) AS amount, [i::INTEGER,(i%9)::INTEGER] AS dims, struct_pack(a:=i%23,b:=i%7=0) AS detail FROM range(32768) r(i)")
 c.execute("CREATE TABLE d.source(id INTEGER, line VARCHAR)");c.execute("BEGIN");c.executemany("INSERT INTO d.source VALUES (?,?)",[(i,lines[i*23]) for i in range(4096)]);c.execute("COMMIT")
 c.execute("CREATE INDEX fact_id ON d.fact(id)")
 c.execute("CHECKPOINT d")
 def receipt(sql):
  q=c.execute(sql);rr=q.fetchall();return dict(count=len(rr),sha=sha(json.dumps(rr,default=str,separators=(',',':'),sort_keys=True).encode()))
 def capture(stage):
  c.execute("CHECKPOINT d");z=p.read_bytes();out=root/(label+'-'+stage+'.duckdb');out.write_bytes(z)
  def info(q):
   a=c.execute(q);rr=a.fetchall();names=[x[0] for x in a.description];return [dict(zip(names,x)) for x in rr]
  rows.append(dict(profile=label+'-'+stage,storage=version,blockSize=bs,rowGroup=rg,sourceBytes=len(z),sourceSHA=sha(z),file=out.name,dbsize=info("PRAGMA database_size"),dbs=info("select database_name,tags from duckdb_databases() where database_name='d'"),fact=info("PRAGMA storage_info('d.fact')"),source=info("PRAGMA storage_info('d.source')"),checks=[receipt("select * from d.fact order by id"),receipt("select * from d.source order by id"),receipt("select group_id,count(*),sum(amount),min(value),max(value) from d.fact where id between 3000 and 22000 group by group_id order by group_id")]))
 capture('base')
 c.execute("BEGIN");c.execute("UPDATE d.fact SET label='changed',value=value+1 WHERE id%257=0");c.execute("DELETE FROM d.fact WHERE id%389=0");c.execute("INSERT INTO d.fact SELECT i::BIGINT,(i//64)::INTEGER,i*0.125,'new',(i%307)::DECIMAL(12,2),[i::INTEGER,(i%9)::INTEGER],struct_pack(a:=i%23,b:=i%7=0) FROM range(32768,32832) r(i)");c.execute("COMMIT")
 capture('updated');c.execute("DETACH d");c.close()
print(json.dumps(dict(engine=duckdb.__version__,rows=rows),default=str,separators=(',',':')))
