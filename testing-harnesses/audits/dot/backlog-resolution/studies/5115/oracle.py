import gzip,json,sqlite3,hashlib
c=sqlite3.connect(':memory:')
for tbl,file in [('a','fixtures/sqlite5003/base.jsonl.gz'),('b','fixtures/pypi4979/events.jsonl.gz')]:
 c.execute(f'create table {tbl}(id text primary key, project text, size integer)')
 with gzip.open(file,'rt') as f:
  rows=[]
  for line in f:
   x=json.loads(line)
   if tbl=='a':x=json.loads(x['value'])
   rows.append((x['id'],x['project'],x['v']))
 c.executemany(f'insert into {tbl} values (?,?,?)',rows)
for field in ('id','size','project'):
 for tbl in ('a','b'):c.execute(f'create index {tbl}_{field} on {tbl}({field},id)')
 for mode in ('left','semi','anti'):
  if mode=='left':q=f'select b.{field},b.id,a.id from b left join a on a.{field}=b.{field} order by b.{field},b.id,a.id'
  else:q=f'select b.{field},b.id,null from b where {"not " if mode=="anti" else ""}exists(select 1 from a where a.{field}=b.{field}) order by b.{field},b.id'
  full=not (field=='project' and mode=='left');h=hashlib.sha256();n=0;unmatched=0
  if not full:q+=' limit 2500'
  for k,b,a in c.execute(q):h.update(f'{k}\t{b}\t{a if a is not None else "-"}\n'.encode());n+=1;unmatched+=a is None
  print(json.dumps(dict(field=field,mode=mode,full=full,rows=n,missing_side=unmatched,sha=h.hexdigest(),sqlite=sqlite3.sqlite_version)))
