import gzip,json,sqlite3,hashlib
db=sqlite3.connect(":memory:")
for table,file in [('a','fixtures/sqlite5003/base.jsonl.gz'),('b','fixtures/pypi4979/events.jsonl.gz')]:
 db.execute(f"create table {table}(id text primary key, project text, size integer)")
 with gzip.open(file,'rt') as f:
  rows=[]
  for line in f:
   r=json.loads(line)
   if table=='a':r=json.loads(r['value'])
   rows.append((r['id'],r['project'],r['v']))
 db.executemany(f'insert into {table} values (?,?,?)',rows)
for field in ['id','size','project']:
 db.execute(f'create index a_{field} on a({field},id)')
 db.execute(f'create index b_{field} on b({field},id)')
 h=hashlib.sha256();n=0;left_only=0;right_only=0
 prefix=hashlib.sha256();pn=0
 for k,a,b in db.execute(f'select a.{field},a.id,b.id from a join b on a.{field}=b.{field} order by a.{field},a.id,b.id limit 2500'):
  prefix.update(f'{k}\t{a}\t{b}\n'.encode());pn+=1
 if field=='project':
  q=f"""with aa as (select {field} as k,count(*) as n from a group by k),bb as (select {field} as k,count(*) as n from b group by k) select aa.k,aa.n,bb.n from aa join bb on aa.k=bb.k order by aa.k"""
  for k,a,b in db.execute(q):
   h.update(f'{k}\t{a}\t{b}\n'.encode());n+=a*b
 else:
  q=f"select a.{field},a.id,b.id from a join b on a.{field}=b.{field} order by a.{field},a.id,b.id"
  for k,a,b in db.execute(q):
   h.update(f'{k}\t{a}\t{b}\n'.encode());n+=1
 for ta,tb in [('a','b'),('b','a')]:
  count=db.execute(f'select count(*) from {ta} where not exists(select 1 from {tb} where {tb}.{field}={ta}.{field})').fetchone()[0]
  if ta=='a':left_only=count
  else:right_only=count
 print(json.dumps(dict(field=field,rows=n,left_only=left_only,right_only=right_only,sha256=h.hexdigest(),sqlite=sqlite3.sqlite_version,prefix_sha=prefix.hexdigest(),prefix_rows=pn),sort_keys=True))
