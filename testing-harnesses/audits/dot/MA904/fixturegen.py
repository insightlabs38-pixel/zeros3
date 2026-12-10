from pathlib import Path
import hashlib,sqlite3,struct
base=Path(__file__).resolve().parent/"data"
for ps in (16384,65536):
 name=f"plain{ps//1024}k"
 f=base/(name+".db")
 if f.exists():f.unlink()
 c=sqlite3.connect(f)
 c.execute(f"PRAGMA page_size={ps}")
 c.execute("CREATE TABLE rows (id INTEGER PRIMARY KEY, value BLOB)")
 for i in range(1400):
  c.execute("INSERT INTO rows VALUES (?,?)",(i,hashlib.shake_256(struct.pack("<II",ps,i)).digest(640+(i%91))))
 c.commit()
 assert c.execute("PRAGMA integrity_check").fetchone()==("ok",)
 pages=c.execute("PRAGMA page_count").fetchone()[0];c.close()
 d=f.read_bytes();assert len(d)==ps*pages
 print(name,sqlite3.sqlite_version,len(d),hashlib.sha256(d).hexdigest())
