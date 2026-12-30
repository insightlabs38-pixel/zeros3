import duckdb,pathlib,sys,json,hashlib
root=pathlib.Path(sys.argv[1]);out=[];sha=lambda b:hashlib.sha256(b).hexdigest()
for x in json.load(open('studies/4717/out/source.json'))['rows']:
 p=root/x['file'];assert sha(p.read_bytes())==x['sourceSHA'];c=duckdb.connect(str(p),read_only=True);c.execute("SET threads=1")
 def receipt(sql):
  rr=c.execute(sql).fetchall();return dict(count=len(rr),sha=sha(json.dumps(rr,default=str,separators=(',',':'),sort_keys=True).encode()))
 checks=[receipt("select * from fact order by id"),receipt("select * from source order by id"),receipt("select group_id,count(*),sum(amount),min(value),max(value) from fact where id between 3000 and 22000 group by group_id order by group_id")]
 assert checks==x['checks'];version=c.execute("select tags from duckdb_databases() where database_name not in ('system','temp')").fetchall();c.close();assert sha(p.read_bytes())==x['sourceSHA'];out.append(dict(profile=x['profile'],checks=checks,storageTags=version))
print(json.dumps(dict(rows=out),default=str,separators=(',',':')))
