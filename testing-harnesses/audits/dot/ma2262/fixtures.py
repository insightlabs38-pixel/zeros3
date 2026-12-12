from contextlib import closing
from pathlib import Path
import hashlib,random,shutil,sqlite3,sys

root=Path(sys.argv[1])
root.mkdir(parents=True,exist_ok=True)
print("sqlite", sqlite3.sqlite_version, "python", sys.version.split()[0])
for lane in ('sqlite_sparse','sqlite_dense'):
    db=root / (lane+'.working')
    db.unlink(missing_ok=True)
    random_bytes=random.Random(2262)
    for version in range(3):
        with closing(sqlite3.connect(db)) as c:
            if version==0:
                c.execute('PRAGMA page_size=4096')
                c.execute('PRAGMA journal_mode=DELETE')
                c.execute('CREATE TABLE rows(id INTEGER PRIMARY KEY, seq INTEGER, payload BLOB)')
                for key in range(80):
                    if lane=='sqlite_sparse':
                        c.execute('INSERT INTO rows VALUES(?, ?, zeroblob(?))',(key,0,131072))
                    else:
                        c.execute('INSERT INTO rows VALUES(?, ?, ?)',(key,0,random_bytes.randbytes(131072)))
            for key in range(version,80,13):
                c.execute('UPDATE rows SET seq=? WHERE id=?',(version,key))
                with c.blobopen('rows','payload',key) as b:
                    b.seek(4096*(version+1))
                    b.write(random_bytes.randbytes(1536))
            c.commit()
            assert c.execute('PRAGMA quick_check').fetchone()==('ok',)
        artifact=root / f'{lane}-{version}.db'
        shutil.copyfile(db,artifact)
        with artifact.open('rb') as f:
            print(f'{artifact.name} {artifact.stat().st_size} {hashlib.file_digest(f,"sha256").hexdigest()}')
    db.unlink()
