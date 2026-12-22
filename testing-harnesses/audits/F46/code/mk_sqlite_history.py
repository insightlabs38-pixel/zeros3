#!/usr/bin/env python3
"""Authentic database page-write history: a SQLite file (4 KiB pages, rollback journal) inside a fixed-size
volume. Rows are real files of the given trees (path, size, content), with an index on path and a word table.
Each transaction of TXN file operations (insert/update/delete moving TREE[i-1] -> TREE[i]) is one generation;
its trace is the 4 KiB pages of the volume that differ from the previous generation. Digests are computed here.

usage: mk_sqlite_history.py OUTDIR VOL_MIB TXN MAXGENS TREE0 TREE1 [...]
"""
import hashlib, json, os, re, sqlite3, struct, sys

BLK = 4096
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from mk_ext4_history import write_trace, sha_file  # noqa: E402


def listing(root):
    out = {}
    for dp, dns, fns in os.walk(root):
        dns.sort()
        for f in sorted(fns):
            p = os.path.join(dp, f)
            if os.path.isfile(p) and not os.path.islink(p):
                out[os.path.relpath(p, root)] = p
    return out


def words(b):
    return sorted(set(re.findall(rb'[A-Za-z_][A-Za-z0-9_]{3,15}', b)))[:40]


def main():
    out, vol_mib, txn, maxgens = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), int(sys.argv[4])
    trees = sys.argv[5:]
    os.makedirs(out, exist_ok=True)
    size = vol_mib << 20
    db = os.path.join(out, 'work.db')
    for p in (db, db + '-journal'):
        if os.path.exists(p):
            os.remove(p)
    con = sqlite3.connect(db, isolation_level=None)
    con.execute('PRAGMA page_size=4096')
    con.execute('PRAGMA journal_mode=DELETE')
    con.execute('PRAGMA synchronous=FULL')
    con.execute('CREATE TABLE files(path TEXT PRIMARY KEY, size INTEGER, sha TEXT, body BLOB)')
    con.execute('CREATE TABLE words(word TEXT, path TEXT)')
    con.execute('CREATE INDEX words_w ON words(word)')

    def put(path, src):
        b = open(src, 'rb').read()
        con.execute('INSERT OR REPLACE INTO files VALUES(?,?,?,?)', (path, len(b), hashlib.sha256(b).hexdigest(), b))
        con.execute('DELETE FROM words WHERE path=?', (path,))
        con.executemany('INSERT INTO words VALUES(?,?)', [(w.decode(), path) for w in words(b)])

    cur = listing(trees[0])
    con.execute('BEGIN')
    for k, p in cur.items():
        put(k, p)
    con.execute('COMMIT')

    def image():
        b = open(db, 'rb').read()
        if len(b) > size:
            raise SystemExit('database outgrew the volume')
        return b + bytes(size - len(b))

    raw = os.path.join(out, 'base.raw')
    prev = open(db, 'rb').read()
    with open(raw, 'wb') as f:
        f.write(prev)
        f.truncate(size)
    meta = dict(kind='sqlite', size=size, block=BLK, trees=trees, gens=[dict(gen=0, sha256=sha_file(raw), trace=None)])
    g = 0
    for i in range(1, len(trees)):
        nxt = listing(trees[i])
        ops = [('del', k) for k in sorted(set(cur) - set(nxt))]
        for k in sorted(nxt):
            if k not in cur or open(cur[k], 'rb').read() != open(nxt[k], 'rb').read():
                ops.append(('put', k))
        for j in range(0, len(ops), txn):
            if g >= maxgens:
                break
            con.execute('BEGIN')
            for kind, k in ops[j:j + txn]:
                if kind == 'del':
                    con.execute('DELETE FROM files WHERE path=?', (k,))
                    con.execute('DELETE FROM words WHERE path=?', (k,))
                else:
                    put(k, nxt[k])
            con.execute('COMMIT')
            now = open(db, 'rb').read()
            runs = []
            n = max(len(now), len(prev))
            a, b = prev.ljust(n, b'\0'), now.ljust(n, b'\0')
            for o in range(0, n, BLK):
                if a[o:o + BLK] != b[o:o + BLK]:
                    if runs and runs[-1][0] + len(runs[-1][1]) == o:
                        runs[-1][1].extend(b[o:o + BLK])
                    else:
                        runs.append([o, bytearray(b[o:o + BLK])])
            g += 1
            tp = os.path.join(out, f'g{g:04d}.trace')
            write_trace(tp, runs)
            prev = now
            h = hashlib.sha256(now)
            h.update(bytes(size - len(now)))
            meta['gens'].append(dict(gen=g, sha256=h.hexdigest(), runs=len(runs), bytes=sum(len(r[1]) for r in runs),
                                     trace=os.path.basename(tp), db_bytes=len(now)))
            print(f'gen {g}: runs {len(runs)} bytes {meta["gens"][-1]["bytes"]} db {len(now)}', flush=True)
        cur = nxt
    con.close()
    os.remove(db)
    with open(os.path.join(out, 'meta.json'), 'w') as f:
        json.dump(meta, f, indent=1)


if __name__ == '__main__':
    main()
