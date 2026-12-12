from contextlib import closing
from pathlib import Path
import hashlib,random,shutil,sqlite3,sys
root=Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
print("sqlite",sqlite3.sqlite_version,"python",sys.version.split()[0])
geometry=[('sqlite_1k_interleaved',1024,lambda k:k%5<3),
          ('sqlite_16k_clustered',16384,lambda k:24<=k<72),
          ('sqlite_16k_populated',16384,lambda k:False)]
for lane,page_size,use_zero in geometry:
    db=root/(lane+'.working'); db.unlink(missing_ok=True)
    rng=random.Random(226943+page_size)
    for v in range(3):
        with closing(sqlite3.connect(db)) as c:
            if v==0:
                c.execute(f'PRAGMA page_size={page_size}')
                c.execute('PRAGMA journal_mode=DELETE')
                c.execute('CREATE TABLE meta(id INTEGER PRIMARY KEY, rev INTEGER, body BLOB)')
                for i in range(72):
                    # Distinct schema, row count, sizing, page topology and
                    # zero placement relative to the original discovery set.
                    size=65536+(i%9)*2048
                    if use_zero(i):
                        c.execute('INSERT INTO meta VALUES (?, ?, zeroblob(?))',(i,v,size))
                    else:
                        c.execute('INSERT INTO meta VALUES (?, ?, ?)',(i,v,rng.randbytes(size)))
            for i in range(v,72,7):
                c.execute('UPDATE meta SET rev=? WHERE id=?',(v,i))
                with c.blobopen('meta','body',i) as b:
                    b.seek((v+1)*733)
                    b.write(rng.randbytes(1500+(i%3)*320))
            c.commit()
            assert c.execute('PRAGMA quick_check').fetchone()==('ok',)
        p=root/f'{lane}-{v}.db';shutil.copyfile(db,p)
        with p.open('rb') as f:
            print(p.name,'page',page_size,'size',p.stat().st_size,'sha256',hashlib.file_digest(f,'sha256').hexdigest())
    db.unlink()
