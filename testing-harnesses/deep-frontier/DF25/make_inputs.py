#!/usr/bin/env python3
"""Build the DF25 panel under OUT from the DF20 corpus (fetched by ../DF20/fetch.py) and downloads.

Authentic histories are linked as published (decoded objects and their original .tgz/.tar.xz wires).
SQLite histories are producer-regenerated: version i is a copy of version i-1 with the authentic JSON
release i applied as row upserts and deletes (an in-place update, as an application would make).
Random controls come from a fixed seed. Every output is listed with its SHA-256 in OUT/panel.sha256.
"""
import hashlib, json, os, random, shutil, sqlite3, sys
from pathlib import Path

out, df20 = Path(sys.argv[1]), Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)

def link(src, dst):
    dst = out / dst
    dst.parent.mkdir(parents=True, exist_ok=True)
    if not dst.exists():
        os.symlink(src.resolve(), dst)

for f in df20.iterdir():
    if f.name.endswith(".part"):
        continue
    link(f, "df20/" + f.name)

def flat(prefix, v, rows):
    if isinstance(v, dict):
        for k in sorted(v):
            flat(prefix + "/" + k, v[k], rows)
    else:
        rows[prefix] = json.dumps(v, sort_keys=True)

def sqlite_history(name, files):
    d = out / "sqlite" / name
    d.mkdir(parents=True, exist_ok=True)
    prev = None
    for i, f in enumerate(files):
        db = d / f"v{i}.db"
        if db.exists():
            prev = db
            continue
        tmp = db.with_suffix(".tmp")
        tmp.unlink(missing_ok=True)
        if prev:
            shutil.copyfile(prev, tmp)
        con = sqlite3.connect(tmp, isolation_level=None)
        con.execute("PRAGMA journal_mode=DELETE")
        con.execute("CREATE TABLE IF NOT EXISTS kv(path TEXT PRIMARY KEY, val TEXT NOT NULL)")
        con.execute("CREATE INDEX IF NOT EXISTS kv_val ON kv(val)")
        rows = {}
        flat("", json.loads(f.read_bytes()), rows)
        have = dict(con.execute("SELECT path, val FROM kv"))
        con.execute("BEGIN")
        for p in sorted(set(have) - set(rows)):
            con.execute("DELETE FROM kv WHERE path=?", (p,))
        for p in sorted(rows):
            if have.get(p) != rows[p]:
                con.execute("INSERT OR REPLACE INTO kv(path, val) VALUES(?, ?)", (p, rows[p]))
        con.execute("COMMIT")
        con.close()
        tmp.rename(db)
        prev = db

mime = ["1.49.0", "1.50.0", "1.51.0", "1.52.0"]
sqlite_history("mime", [df20 / f"mime-db-{v}.json" for v in mime])
can = ["30001720", "30001750", "30001780", "30001800"]
sqlite_history("caniuse", [df20 / f"caniuse-1.0.{v}.json" for v in can])

rnd = out / "rnd"
rnd.mkdir(exist_ok=True)
r = random.Random(25)
for i in range(3):
    p = rnd / f"r{i}.bin"
    if not p.exists():
        p.write_bytes(r.randbytes(4 << 20))

with (out / "panel.sha256").open("w") as m:
    for p in sorted(out.rglob("*")):
        if p.is_file() and p.name != "panel.sha256" and p.suffix != ".log":
            h = hashlib.sha256(p.read_bytes()).hexdigest()
            m.write(f"{h}  {p.relative_to(out)}\n")
