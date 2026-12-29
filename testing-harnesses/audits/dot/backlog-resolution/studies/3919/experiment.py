"""Actual SQLite producer, independent guarded read-only VFS query."""
import pathlib,sys,re,json,sqlite3,hashlib
from readonly_vfs import query,version
sha=lambda x:hashlib.sha256(x).hexdigest()
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(source)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=source.decode().splitlines()[180000:196384]
queries=[
 ('point','SELECT id,symbol,n,hex(body) FROM items WHERE id=901'),
 ('missing','SELECT id FROM items WHERE id=1000000'),
 ('range','SELECT id,n FROM items WHERE id BETWEEN 1000 AND 1049 ORDER BY id'),
 ('cover','SELECT id,symbol,n FROM items WHERE symbol=\'func\' ORDER BY n,id LIMIT 20'),
 ('noncover','SELECT id,hex(body) FROM items WHERE symbol=\'func\' ORDER BY n,id LIMIT 20'),
 ('overflow','SELECT id,hex(body) FROM items WHERE id=1024'),
 ('scan','SELECT count(*) FROM items WHERE instr(body,\'return\')>0'),
 ('without-rowid','SELECT id,n,hex(body) FROM keyed WHERE id BETWEEN 2000 AND 2004 ORDER BY id')
]
def union(rows):
 out=[]
 for a,b in sorted(rows):
  if out and a<=out[-1][1]:out[-1]=(out[-1][0],max(b,out[-1][1]))
  else:out.append((a,b))
 return out
def run(directory):
 files=[];results=[]
 for page in (4096,16384):
  path=directory/f'{page}.db'
  if path.exists():path.unlink()
  con=sqlite3.connect(path)
  con.execute(f'PRAGMA page_size={page}');con.execute('PRAGMA journal_mode=DELETE')
  con.execute('CREATE TABLE items(id INTEGER PRIMARY KEY,symbol TEXT,n INTEGER,body BLOB)')
  con.execute('CREATE INDEX items_by_symbol ON items(symbol,n,id)')
  con.execute('CREATE TABLE keyed(id INTEGER PRIMARY KEY,n INTEGER,body BLOB) WITHOUT ROWID')
  rows=[]
  for i,x in enumerate(lines):
   token=next(iter(re.findall(r'\w+',x)),None);data=x.encode()
   if i%512==0:data+=source[i*32:i*32+12000] # actual overflow source material
   rows.append((i,token,len(data),data))
  con.executemany('INSERT INTO items VALUES(?,?,?,?)',rows);con.executemany('INSERT INTO keyed VALUES(?,?,?)',[(i,n,b)for i,_,n,b in rows]);con.commit();con.execute('VACUUM');assert con.execute('PRAGMA integrity_check').fetchone()==('ok',);con.close()
  raw=path.read_bytes();assert raw[:16]==b'SQLite format 3\0' and raw[18:20]==b'\x01\x01'
  files.append(dict(file=path.name,size=len(raw),sha=sha(raw),page=page,producer=sqlite3.sqlite_version,reader=version()))
  with sqlite3.connect('file:'+str(path)+'?mode=ro',uri=True) as stock:
   for name,sql in queries:
    expected=[[None if v is None else str(v)for v in r]for r in stock.execute(sql)]
    got,trace=query(len(raw),sql,lambda a,n:raw[a:a+n]);assert got==expected
    parts=[(a,b,raw[a:b])for a,b in union(trace)]
    def guarded(a,n):
     for lo,hi,v in parts:
      if lo<=a and a+n<=hi:return v[a-lo:a-lo+n]
     raise IOError('unproved range')
    again,trace2=query(len(raw),sql,guarded);assert again==expected and trace2==trace
    # Remove all coverage of the first header byte. No fallback is available.
    def missing(a,n):
     if a==0:raise IOError('header omitted')
     return guarded(a,n)
    try:query(len(raw),sql,missing)
    except IOError:pass
    else:raise AssertionError('missing header accepted')
    results.append(dict(file=path.name,name=name,sql=sql,rows=len(expected),value_sha=sha(json.dumps(expected,separators=(',',':')).encode()),source_bytes=sum(b-a for a,b,v in parts),reads=len(trace),ranges=[dict(offset=a,length=b-a,sha=sha(v))for a,b,v in parts],query_plan=[list(r)for r in stock.execute('EXPLAIN QUERY PLAN '+sql)]))
 return dict(files=files,results=results)
if __name__=='__main__':print(json.dumps(run(pathlib.Path(sys.argv[1])),sort_keys=True,separators=(',',':')))
