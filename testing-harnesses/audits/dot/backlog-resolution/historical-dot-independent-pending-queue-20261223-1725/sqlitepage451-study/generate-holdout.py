"""Held-out real SQLite layout: variable text payloads, WITHOUT ROWID,
secondary indexes, partial appends/updates, deletes before and after VACUUM."""
import hashlib,json,random,sqlite3,sys,shutil
from pathlib import Path
root=Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
data=Path(sys.argv[2]).read_bytes()
receipts=[]
for ps in (4096,16384):
    rng=random.Random(451+ps)
    live=root/f'live-{ps}.sqlite';live.unlink(missing_ok=True)
    db=sqlite3.connect(live);db.execute(f'PRAGMA page_size={ps}');db.execute('PRAGMA journal_mode=DELETE');db.execute('PRAGMA synchronous=FULL')
    db.executescript('CREATE TABLE telemetry(group_id INTEGER NOT NULL, seq INTEGER NOT NULL, timecode INTEGER NOT NULL, payload BLOB NOT NULL, PRIMARY KEY(group_id,seq)) WITHOUT ROWID; CREATE INDEX chronological ON telemetry(timecode,group_id);')
    def blob(i):
        n=300+(i*37)%5000;off=(i*8191+ps)%(len(data)-n);return data[off:off+n]
    def save(i,op):
        db.commit();assert db.execute('PRAGMA integrity_check').fetchone()==('ok',)
        pages=db.execute('PRAGMA page_count').fetchone()[0];rows=db.execute('SELECT count(*) FROM telemetry').fetchone()[0]
        dest=root/f'p{ps}-{i}.sqlite';shutil.copyfile(live,dest)
        b=dest.read_bytes();receipts.append(dict(file=dest.name,op=op,pages=pages,rows=rows,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
    db.executemany('INSERT INTO telemetry VALUES(?,?,?,?)',((i%47,i,i*7,blob(i)) for i in range(512)))
    save(0,'baseline')
    for i in rng.sample(range(512),32):
        old=blob(i);off=rng.randrange(0,len(old)-32);changed=old[:off]+bytes(rng.randrange(256) for _ in range(32))+old[off+32:]
        db.execute('UPDATE telemetry SET payload=?,timecode=? WHERE group_id=? AND seq=?',(changed,i*7+10000,i%47,i))
    save(1,'sparse payload and index updates')
    db.executemany('INSERT INTO telemetry VALUES(?,?,?,?)',((i%47,i,i*7,blob(i)) for i in range(512,640)))
    db.execute('DELETE FROM telemetry WHERE seq%7=0')
    save(2,'append and delete, retain free pages')
    db.execute('VACUUM');save(3,'VACUUM')
    db.close();live.unlink()
print(json.dumps(dict(sqlite=sqlite3.sqlite_version,source_sha=hashlib.sha256(data).hexdigest(),files=receipts),indent=2))
