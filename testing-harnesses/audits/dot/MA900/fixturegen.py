from pathlib import Path
import hashlib,sqlite3,struct
base=Path(__file__).resolve().parent/"data"
for name,ps,count,width in (("small_pages_wide",512,15000,1200),("ordinary_wide",4096,13000,2300),("small_control",4096,340,610)):
 f=base/(name+".db")
 if f.exists():f.unlink()
 conn=sqlite3.connect(f)
 conn.execute(f"PRAGMA page_size={ps}")
 conn.execute("PRAGMA journal_mode=OFF")
 conn.execute("CREATE TABLE body(id INTEGER PRIMARY KEY, content BLOB)")
 for i in range(count):
  n=width+(17*i)%477
  b=hashlib.shake_256(b"ma900"+struct.pack("<II",ps,i)).digest(n)
  conn.execute("INSERT INTO body VALUES (?,?)",(i*2+1,b))
 conn.commit()
 assert list(conn.execute("PRAGMA integrity_check"))==[("ok",)]
 pages=conn.execute("PRAGMA page_count").fetchone()[0]
 assert list(conn.execute("PRAGMA page_size"))==[(ps,)]
 conn.close()
 data=f.read_bytes()
 assert len(data)==pages*ps
 print(name,sqlite3.sqlite_version,ps,pages,len(data),hashlib.sha256(data).hexdigest())
