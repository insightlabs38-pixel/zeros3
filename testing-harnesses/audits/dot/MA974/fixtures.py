from pathlib import Path
import hashlib
import sqlite3

base=Path(__file__).resolve().parent/'data'
for size,n in [(1024,1900),(4096,1700)]:
    path=base/f'audit-{size}.db'
    if not path.exists():
        temp=path.with_suffix('.pending')
        if temp.exists():temp.unlink()
        with sqlite3.connect(temp) as db:
            db.execute('pragma journal_mode=delete')
            db.execute(f'pragma page_size={size}')
            db.execute('create table R(k integer primary key, b blob)')
            db.executemany('insert into R values(?,?)',
                  ((i,hashlib.shake_256(f'{i}#{size}#sqlite stream MA974'.encode()).digest(110+i%190+((5000 if size==4096 else 1400) if i%9==0 else 0))) for i in range(n)))
            db.execute('delete from R where (k/39)%4=2')
            db.commit()
        temp.replace(path)
    with sqlite3.connect(f'file:{path}?mode=ro',uri=True) as db:
        assert db.execute('pragma integrity_check').fetchone()[0]=='ok'
        print(f'ps={size} free={db.execute("pragma freelist_count").fetchone()[0]} bytes={path.stat().st_size} sha256={hashlib.sha256(path.read_bytes()).hexdigest()} sqlite={sqlite3.sqlite_version}')
