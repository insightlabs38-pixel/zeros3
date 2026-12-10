from pathlib import Path
import hashlib,sqlite3,struct
base=Path(__file__).resolve().parent/"data"
for name,ps,widen in (("ordinary4k",4096,False),("overflow4k",4096,True),("overflow16k",16384,True),("overflow64k",65536,True)):
 f=base/(name+".db")
 if f.exists():f.unlink()
 conn=sqlite3.connect(f)
 conn.execute(f"PRAGMA page_size={ps}")
 conn.execute("PRAGMA journal_mode=OFF")
 conn.execute("CREATE TABLE blocks (seq INTEGER PRIMARY KEY, value BLOB, category TEXT)")
 nrows=330 if not widen else 61
 for i in range(nrows):
  n=(3*ps+(i*103)%701+397) if widen and i%5 in (0,1,2) else 450+(i*109)%530
  b=hashlib.shake_256(b"ma899"+struct.pack("<II",ps,i)).digest(n)
  conn.execute("INSERT INTO blocks VALUES (?,?,?)",(2*i+1,b,f"kind-{i%4}"))
 if widen:
  conn.execute("DELETE FROM blocks WHERE seq % 13 = 0")
 conn.commit()
 assert conn.execute("PRAGMA integrity_check").fetchone()==("ok",)
 count=conn.execute("PRAGMA page_count").fetchone()[0]
 assert conn.execute("PRAGMA page_size").fetchone()==(ps,)
 conn.close()
 b=f.read_bytes()
 assert len(b)==count*ps
 print(name,sqlite3.sqlite_version,ps,count,len(b),hashlib.sha256(b).hexdigest())
