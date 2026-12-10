from pathlib import Path
import hashlib,sqlite3,struct
base=Path(__file__).resolve().parent
for name,ps,rows,width,versions in (("small-updates",4096,120,550,24),("overflow-updates",65536,12,135000,16),("vacuum-churn",4096,260,820,16)):
    out=base/"data"/name
    out.mkdir(parents=True,exist_ok=True)
    f=base/"tmp"/(name+".db")
    if f.exists():f.unlink()
    c=sqlite3.connect(f)
    c.execute(f"PRAGMA page_size={ps}")
    c.execute("PRAGMA journal_mode=DELETE")
    c.execute("CREATE TABLE records(id INTEGER PRIMARY KEY, block BLOB, label TEXT)")
    def body(i,v):
        return hashlib.shake_256(name.encode()+struct.pack("<II",i,v)).digest(width+(i%61))
    c.executemany("INSERT INTO records VALUES (?,?,?)",[(i,body(i,0),f"bucket-{i%29}") for i in range(rows)])
    c.commit()
    for v in range(versions):
        if v>0:
            if name=="vacuum-churn":
                c.executemany("DELETE FROM records WHERE id=?",[((v*13+i)%rows,) for i in range(8)])
                c.executemany("INSERT OR REPLACE INTO records VALUES (?,?,?)",[((v*13+i)%rows,body((v*13+i)%rows,v),f"v-{v}-{i}") for i in range(8)])
                c.commit()
                if v%4==0:c.execute("VACUUM")
            else:
                i=(v*13)%rows
                c.execute("UPDATE records SET block=? WHERE id=?",(body(i,v),i))
                c.commit()
        assert c.execute("PRAGMA integrity_check").fetchone()==("ok",)
        p=out/f"{v:02d}.db"
        data=f.read_bytes()
        assert len(data)%ps==0
        p.write_bytes(data)
        print(name,v,sqlite3.sqlite_version,ps,len(data),hashlib.sha256(data).hexdigest())
    c.close()
    f.unlink()
