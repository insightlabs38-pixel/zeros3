#!/usr/bin/env python3
"""F16 external control: a conventional B-tree table (SQLite) holding one row per object version.

Durable like the engine's acknowledged PUT: WAL journal, synchronous=FULL, one transaction per PUT.
Row: bucket, key, version, size, SHA-256, MD5, content type, mtime, codec, body (raw DEFLATE level 6
per object, or raw). Unique index on (bucket, key, version). Maintenance = checkpoint + VACUUM.
Reads: every key by the index, SHA-256 checked; timings include the Python client and are only a
rough reference (the byte and write-byte columns are the comparison).
usage: sqlite_control.py DUMP FAMILY STOREDIR OUT.jsonl [deflate|raw]
"""
import hashlib, json, os, sqlite3, sys, time, zlib


def proc_io(field):
    for line in open('/proc/self/io'):
        k, v = line.split(':')
        if k == field:
            return int(v)
    return 0


def alloc(d):
    a = b = n = 0
    for root, _, files in os.walk(d):
        for f in files:
            st = os.stat(os.path.join(root, f))
            a += st.st_size
            b += st.st_blocks * 512
            n += 1
    return a, b, n


def objects(path):
    with open(path, 'rb') as f:
        while True:
            hdr = f.readline()
            if not hdr:
                return
            key, n = hdr.rstrip(b'\n').rsplit(b'\t', 1)
            yield key.decode(), f.read(int(n))


def pct(xs, p):
    xs = sorted(xs)
    return xs[min(len(xs) - 1, int(p * len(xs)))] * 1e6 if xs else 0


def main():
    dump, fam, d, out = sys.argv[1:5]
    codec = sys.argv[5] if len(sys.argv) > 5 else 'deflate'
    os.makedirs(d, exist_ok=True)
    db = os.path.join(d, 'store.db')
    for suffix in ('', '-wal', '-shm'):
        if os.path.exists(db + suffix):
            os.remove(db + suffix)
    c = sqlite3.connect(db, isolation_level=None)
    c.execute('PRAGMA page_size=4096')
    c.execute('PRAGMA journal_mode=WAL')
    c.execute('PRAGMA synchronous=FULL')
    c.execute('CREATE TABLE obj(bucket TEXT, key TEXT, ver INTEGER, size INTEGER, sha256 BLOB, md5 BLOB,'
              ' ctype TEXT, mtime INTEGER, codec INTEGER, body BLOB)')
    c.execute('CREATE UNIQUE INDEX obj_key ON obj(bucket, key, ver)')
    rec = {'family': fam, 'lane': 'sqlite', 'codec': codec, 'sqlite': sqlite3.sqlite_version}
    sums, ver = {}, {}
    logical = payload = n = 0
    w0, t0, c0 = proc_io('write_bytes'), time.monotonic(), time.process_time()
    for key, data in objects(dump):
        body = data
        if codec == 'deflate':
            z = zlib.compressobj(6, zlib.DEFLATED, -15)
            body = z.compress(data) + z.flush()
            if len(body) >= len(data):
                body = data
        v = ver.get(key, 0) + 1
        ver[key] = v
        c.execute('BEGIN')
        c.execute('INSERT INTO obj VALUES(?,?,?,?,?,?,?,?,?,?)',
                  ('b', key, v, len(data), hashlib.sha256(data).digest(), hashlib.md5(data).digest(),
                   'application/octet-stream', int(time.time() * 1000), int(body is not data), body))
        c.execute('COMMIT')
        sums[key] = hashlib.sha256(data).digest()
        logical += len(data)
        payload += len(body)
        n += 1
    rec.update(objects=n, keys=len(sums), logical=logical, payload=payload,
               put_wall_s=time.monotonic() - t0, put_cpu_s=time.process_time() - c0,
               put_write_bytes=proc_io('write_bytes') - w0)
    a, b, f = alloc(d)
    rec['after_put'] = {'apparent': a, 'alloc': b, 'files': f}
    w0, t0 = proc_io('write_bytes'), time.monotonic()
    c.execute('PRAGMA wal_checkpoint(TRUNCATE)')
    c.execute('VACUUM')
    c.execute('PRAGMA wal_checkpoint(TRUNCATE)')
    rec['maint_wall_s'], rec['maint_write_bytes'] = time.monotonic() - t0, proc_io('write_bytes') - w0
    a, b, f = alloc(d)
    rec['after_maint'] = {'apparent': a, 'alloc': b, 'files': f,
                          'overhead_per_obj': (b - payload) / max(n, 1)}
    c.close()
    t0 = time.monotonic()
    c = sqlite3.connect(db, isolation_level=None)
    c.execute('PRAGMA journal_mode=WAL')
    lat = []
    q = 'SELECT size, sha256, codec, body FROM obj WHERE bucket=? AND key=? ORDER BY ver DESC LIMIT 1'
    open_s = time.monotonic() - t0
    for key in sorted(sums):
        ts = time.monotonic()
        size, sha, cd, body = c.execute(q, ('b', key)).fetchone()
        data = zlib.decompress(body, -15) if cd else body
        lat.append(time.monotonic() - ts)
        if len(data) != size or hashlib.sha256(data).digest() != sums[key] or sha != sums[key]:
            raise SystemExit('content mismatch ' + key)
    t0 = time.monotonic()
    listed = sum(1 for _ in c.execute('SELECT DISTINCT key FROM obj WHERE bucket=? ORDER BY key', ('b',)))
    rec['read_after_maint'] = {'open_s': open_s, 'get_p50_us': pct(lat, 0.5), 'get_p99_us': pct(lat, 0.99),
                               'list_s': time.monotonic() - t0, 'listed': listed,
                               'integrity': c.execute('PRAGMA integrity_check').fetchone()[0]}
    c.close()
    with open(out, 'a') as f:
        f.write(json.dumps(rec) + '\n')
    print(json.dumps(rec))


if __name__ == '__main__':
    main()
