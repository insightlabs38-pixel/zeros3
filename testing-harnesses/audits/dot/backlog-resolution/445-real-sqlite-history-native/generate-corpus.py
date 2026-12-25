"""Create reproducible real SQLite page-layout histories from exact owner text."""
from pathlib import Path
import sys, sqlite3, hashlib, shutil, json
out=Path(sys.argv[1]);out.mkdir(parents=True, exist_ok=True)
data=Path(sys.argv[2]).read_bytes()
meta=[]
for ps in (4096,16384):
 db=out/f'live-{ps}.sqlite';db.unlink(missing_ok=True)
 conn=sqlite3.connect(db);conn.execute(f'PRAGMA page_size={ps}');conn.execute('PRAGMA journal_mode=DELETE');conn.execute('PRAGMA synchronous=FULL')
 conn.executescript('CREATE TABLE records(id INTEGER PRIMARY KEY, tag TEXT NOT NULL, body BLOB NOT NULL); CREATE INDEX tag_idx ON records(tag);')
 def body(i,k):
  off=(i*97123+k*14107)%(len(data)-3072);return data[off:off+3072]
 def snap(i,op):
  conn.commit()
  assert conn.execute('PRAGMA integrity_check').fetchone()==('ok',)
  count=conn.execute('SELECT count(*) FROM records').fetchone()[0]
  pages=conn.execute('PRAGMA page_count').fetchone()[0]
  free=conn.execute('PRAGMA freelist_count').fetchone()[0]
  conn.close()
  p=out/f'p{ps}-{i}.sqlite';shutil.copyfile(db,p)
  b=p.read_bytes()
  meta.append(dict(path=p.name,operation=op,page_size=ps,rows=count,pages=pages,freelist=free,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
  return sqlite3.connect(db)
 conn.executemany('INSERT INTO records VALUES(?,?,?)', ((i,f'k{i%97:03}',body(i,0)) for i in range(768)))
 conn=snap(0,'base')
 conn.executemany('UPDATE records SET body=? WHERE id=?',((body(i,1),i) for i in range(0,768,31)))
 conn=snap(1,'sparse_update')
 conn.executemany('INSERT INTO records VALUES(?,?,?)',((i,f'k{i%97:03}',body(i,2)) for i in range(768,960)))
 conn=snap(2,'append')
 conn.execute('DELETE FROM records WHERE id%4=0');conn.commit();conn.execute('VACUUM')
 conn=snap(3,'delete_vacuum')
 conn.close();db.unlink()
print(json.dumps(dict(sqlite_version=sqlite3.sqlite_version,source_sha=hashlib.sha256(data).hexdigest(),files=meta),indent=2))
