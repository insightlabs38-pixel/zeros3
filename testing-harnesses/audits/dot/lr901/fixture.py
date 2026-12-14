import hashlib
import os
from pathlib import Path
import sqlite3
from urllib.request import urlopen

p=Path(__file__).resolve().parent/"tmp"
p.mkdir(exist_ok=True)
src="https://raw.githubusercontent.com/lerocha/chinook-database/4a944a942426e1f3263fe539155fb7ef92b04b4a/ChinookDatabase/DataSources/Chinook_Sqlite.sqlite"
want="bdf635be69850bd3be09c9a2dbeef7ddfb80036bd3ef3381383cd03b61e4a61a"
chin=p/"chinook.sqlite"
if chin.is_file():
    body=chin.read_bytes()
else:
    with urlopen(src,timeout=20) as r:
        body=r.read(1500001)
assert len(body)==1067008 and hashlib.sha256(body).hexdigest()==want
assert hashlib.sha1(f"blob {len(body)}\0".encode()+body).hexdigest()=="b559c7394abe5dedc1944483de9d715a7fcaa2e8"
chin.write_bytes(body)
print("Chinook",len(body),want,src)
f=p/"alternating.sqlite"
temp=p/"alternating.sqlite.new"
temp.unlink(missing_ok=True)
with sqlite3.connect(temp) as c:
    c.execute("PRAGMA page_size=8192")
    c.execute("CREATE TABLE telemetry(id INTEGER PRIMARY KEY, kind TEXT NOT NULL, payload BLOB)")
    for i in range(512):
        data=bytes(7865) if i%4<2 else hashlib.shake_128(bytes([i%251,i%11])).digest(7865)
        c.execute("INSERT INTO telemetry VALUES(?,?,?)",(i,"blank" if i%4<2 else "sample",data))
    c.commit()
    assert c.execute("PRAGMA integrity_check").fetchone()==("ok",)
os.replace(temp,f)
print("Mixed SQLite",sqlite3.sqlite_version,hashlib.sha256(f.read_bytes()).hexdigest())
