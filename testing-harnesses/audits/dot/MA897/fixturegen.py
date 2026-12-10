from pathlib import Path
import hashlib, sqlite3, struct
base=Path(__file__).resolve().parent/"data"
for name,ps,widen in (("plain4k",4096,False),("mixed4k",4096,True),("mixed16k",16384,True),("mixed64k",65536,True)):
    f=base/(name+".db")
    if f.exists(): f.unlink()
    conn=sqlite3.connect(f)
    conn.execute(f"PRAGMA page_size={ps}")
    conn.execute("PRAGMA journal_mode=OFF")
    conn.execute("CREATE TABLE x (id INTEGER PRIMARY KEY, payload BLOB)")
    for i in range(196 if not widen else 52):
        n=2*ps+(i%47)+129 if widen and i%4!=0 else 240+(i*73)%420
        data=hashlib.shake_256(struct.pack("<II",ps,i)).digest(n)
        conn.execute("INSERT INTO x VALUES (?,?)",(i,data))
    conn.commit()
    assert conn.execute("PRAGMA integrity_check").fetchone()==("ok",)
    count=conn.execute("PRAGMA page_count").fetchone()[0]
    assert conn.execute("PRAGMA page_size").fetchone()==(ps,)
    conn.close()
    b=f.read_bytes()
    assert len(b)==ps*count
    print(name,sqlite3.sqlite_version,ps,count,len(b),hashlib.sha256(b).hexdigest())
