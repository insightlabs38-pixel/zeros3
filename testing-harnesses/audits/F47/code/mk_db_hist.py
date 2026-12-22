#!/usr/bin/env python3
"""Large-record history: one SQLite database file per version (4 KiB pages), holding every file of an
authentic version tree (path, size, content blob, index on path). Version i applies the file-level
difference TREE[i-1] -> TREE[i] in one transaction to a copy of version i-1's database, so the file is the
page image a real application would leave. Writes OUT/NN/app.db (the only key), and OUT/digests.txt.

usage: mk_db_hist.py HIST_DIR OUT     (HIST_DIR = gen_hist.py output, NN/ version directories)
"""
import hashlib, os, shutil, sqlite3, sys

src, out = sys.argv[1], sys.argv[2]
vers = sorted(d for d in os.listdir(src) if os.path.isdir(os.path.join(src, d)))
os.makedirs(out, exist_ok=True)
prev_files, prev_db = {}, None
dig = []
for v in vers:
    d = os.path.join(out, v)
    os.makedirs(d, exist_ok=True)
    db = os.path.join(d, 'app.db')
    if prev_db:
        shutil.copyfile(prev_db, db)
    con = sqlite3.connect(db)
    con.execute('PRAGMA page_size=4096')
    con.execute('CREATE TABLE IF NOT EXISTS f(path TEXT PRIMARY KEY, size INT, body BLOB)')
    files = {}
    for name in sorted(os.listdir(os.path.join(src, v))):
        p = os.path.join(src, v, name)
        files[name] = open(p, 'rb').read()
    with con:
        for name in prev_files.keys() - files.keys():
            con.execute('DELETE FROM f WHERE path=?', (name,))
        for name, b in files.items():
            if prev_files.get(name) != b:
                con.execute('INSERT OR REPLACE INTO f VALUES (?,?,?)', (name, len(b), b))
    con.close()
    prev_files, prev_db = files, db
    h = hashlib.sha256(open(db, 'rb').read()).hexdigest()
    dig.append(f'{v} {os.path.getsize(db)} {h}')
open(os.path.join(out, 'digests.txt'), 'w').write('\n'.join(dig) + '\n')
