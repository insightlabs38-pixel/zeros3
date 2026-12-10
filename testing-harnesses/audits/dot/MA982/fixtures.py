from pathlib import Path
import hashlib
import sqlite3

base=Path(__file__).resolve().parent/'data'
for size,n in [(512,13400),(1024,8500),(4096,3100)]:
    name=f'current-{size}'
    path=base/f'{name}.db'
    if not path.exists():
        temp=path.with_suffix('.pending')
        if temp.exists():temp.unlink()
        with sqlite3.connect(temp) as db:
            db.execute('pragma journal_mode=delete')
            db.execute(f'pragma page_size={size}')
            db.execute('create table stable_rows(k integer primary key, family text, b blob)')
            db.executemany('insert into stable_rows values(?,?,?)',
                  ((i,f"lane-{i%43}",hashlib.shake_256(f'{i}#{size}#DF6566 independent SQLite'.encode()).digest(230+i%270+((5000 if size==4096 else 1800) if i%13==0 else 0))) for i in range(n)))
            db.execute('create index lane on stable_rows(family,k)')
            db.execute('delete from stable_rows where (k/47)%7=1')
            db.commit()
        temp.replace(path)
    with sqlite3.connect(f'file:{path}?mode=ro',uri=True) as db:
        assert db.execute('pragma integrity_check').fetchone()[0]=='ok'
        assert path.stat().st_size>=1<<20
        print(f'ps={size} free={db.execute("pragma freelist_count").fetchone()[0]} bytes={path.stat().st_size} sha256={hashlib.sha256(path.read_bytes()).hexdigest()} sqlite={sqlite3.sqlite_version}')
