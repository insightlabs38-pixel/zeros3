import hashlib
from pathlib import Path
import sqlite3
p=Path(__file__).resolve().parent/'data'
for name,page,n in [('dense-512',512,43000),('overflow-4096',4096,9000)]:
 file=p/f'{name}.db'
 if not file.exists():
  temp=p/f'{name}.pending'
  if temp.exists(): temp.unlink()
  with sqlite3.connect(temp) as c:
   c.execute('pragma journal_mode=delete')
   c.execute(f'pragma page_size={page}')
   c.execute('pragma auto_vacuum=none')
   c.execute('create table T(id integer primary key, label text not null, body blob not null)')
   for a in range(0,n,400):
    part=[]
    for j in range(a,min(a+400,n)):
     key=f'ZeroS3 page fixture {page}/{j}'.encode()
     body=hashlib.shake_256(key).digest((96+j%220) if page==512 else (250+j%640+(6144 if j%31==0 else 0)))
     part.append((j,f'group-{j%64:03}',body))
    c.executemany('insert into T values(?,?,?)',part)
   c.execute('create index label on T(label)')
   c.execute('delete from T where (id/100)%5=2')
   c.commit()
   assert c.execute('pragma integrity_check').fetchone()[0]=='ok'
  temp.replace(file)
 with sqlite3.connect(f'file:{file}?mode=ro',uri=True) as c:
  pages=c.execute('pragma page_count').fetchone()[0]
  free=c.execute('pragma freelist_count').fetchone()[0]
  assert c.execute('pragma page_size').fetchone()[0]==page and free>0
  assert c.execute('pragma integrity_check').fetchone()[0]=='ok'
 print(f'SQLite={sqlite3.sqlite_version} fixture={name} pages={pages} free={free} size={file.stat().st_size} sha256={hashlib.sha256(file.read_bytes()).hexdigest()}')
