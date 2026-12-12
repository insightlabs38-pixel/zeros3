#!/usr/bin/env python3
"""gen_update.py OUT family...: localized-update and adverse families (deterministic seeds), manifest rows as fetch25.py.
Content pools come from fetched families under OUT (real text and binaries), so pages carry realistic entropy.
  u-sqlite   SQLite 3 database (4 KiB pages) through 12 committed batches of row updates, inserts and deletes
             (real B-tree page churn); one key, a snapshot per batch.
  u-ext4     32 MiB ext4 image (mkfs.ext4, fixed UUID, hash seed and clock) whose files are added, rewritten
             and removed with debugfs -w between 10 snapshots (block-image drift: data, inodes, bitmaps).
  u-blk      48 MiB image of pooled text/binary content; each of 10 versions rewrites 96 random 4 KiB blocks
             in place (the fixed-block best case).
  u-ins      8 MiB text log; each of 10 versions appends 64 KiB and inserts 24 runs of 200-2000 bytes at random
             offsets (shifting edits: the fixed-block worst case).
  u-repeat   24 objects built from a pool of 300 random fragments (2-32 KiB); 3 versions each that replace,
             insert and reorder fragments (repeated high-entropy content, no text redundancy).
"""
import hashlib, os, random, sqlite3, subprocess, sys, tempfile
from pathlib import Path
OUT = Path(sys.argv[1])
# Confirmation families (c-*, frozen in FROZEN.md): seeds +100 and content pools drawn from confirmation corpora.
SEEDOFF = 100 if any(a.startswith("c-") for a in sys.argv[2:]) else 0
CONF = {"d-cratesrc": "c-anyhow", "d-gomod": "c-picomatch", "d-pyreq": "c-fastglob", "d-lodash": "c-fastglob",
        "d-wheelbin": "c-oxlint", "d-esbuild": "c-oxlint"}
def put(d, rows, key, vi, ver, b):
    h = hashlib.sha256(b).hexdigest(); p = d / "obj" / h[:2] / h; p.parent.mkdir(parents=True, exist_ok=True)
    if not p.exists(): p.write_bytes(b)
    rows.append(f"{key}\t{vi}\t{ver}\t{h}\t{len(b)}\t{p}")
def pool(fams, minsz=256, maxsz=1 << 20):
    fams = [CONF.get(f, f) for f in fams] if SEEDOFF else fams
    out = []
    for f in fams:
        m = OUT / f / "manifest.tsv"
        for l in open(m):
            x = l.rstrip("\n").split("\t")
            if minsz <= int(x[4]) <= maxsz:
                out.append(x[5])
    out = sorted(set(out))
    return [open(p, "rb").read() for p in out]
def textlines(r, texts, n):
    t = texts[r.randrange(len(texts))]
    ls = t.split(b"\n")
    i = r.randrange(max(1, len(ls) - n))
    return b"\n".join(ls[i:i + n])
def fin(d, rows, name):
    (d / "manifest.tsv").write_text("\n".join(rows) + "\n")
    print(name, len(rows), sum(int(x.split("\t")[4]) for x in rows), flush=True)
def sqlite_fam(name):
    r = random.Random(2901 + SEEDOFF); d = OUT / name; d.mkdir(exist_ok=True); rows = []
    texts = pool(["d-cratesrc", "d-gomod", "d-pyreq"])
    with tempfile.TemporaryDirectory() as td:
        db = os.path.join(td, "app.db")
        c = sqlite3.connect(db); c.execute("PRAGMA page_size=4096"); c.execute("PRAGMA journal_mode=DELETE")
        c.execute("CREATE TABLE doc(id INTEGER PRIMARY KEY, path TEXT, rev INTEGER, body BLOB)")
        c.execute("CREATE INDEX doc_path ON doc(path)")
        nid = 0
        for i in range(6000):
            nid += 1; c.execute("INSERT INTO doc VALUES(?,?,?,?)", (nid, f"p/{r.randrange(500)}/{nid}", 0, textlines(r, texts, r.randrange(2, 40))))
        c.commit()
        for v in range(12):
            for _ in range(300):   # updates in place (rows grow or shrink)
                i = r.randrange(1, nid + 1); c.execute("UPDATE doc SET rev=rev+1, body=? WHERE id=?", (textlines(r, texts, r.randrange(2, 40)), i))
            for _ in range(250):   # inserts
                nid += 1; c.execute("INSERT INTO doc VALUES(?,?,?,?)", (nid, f"p/{r.randrange(500)}/{nid}", 0, textlines(r, texts, r.randrange(2, 40))))
            for _ in range(120):   # deletes
                c.execute("DELETE FROM doc WHERE id=?", (r.randrange(1, nid + 1),))
            c.commit()
            put(d, rows, "db/app.db", v, str(v), open(db, "rb").read())
        c.close()
    fin(d, rows, name)
def ext4_fam(name):
    r = random.Random(2902 + SEEDOFF); d = OUT / name; d.mkdir(exist_ok=True); rows = []
    texts = pool(["d-cratesrc", "d-gomod", "d-pyreq", "d-lodash"], 512, 256 << 10)
    bins = pool(["d-wheelbin", "d-esbuild"], 4 << 10, 16 << 20)
    env = dict(os.environ, E2FSPROGS_FAKE_TIME="1797000000")
    with tempfile.TemporaryDirectory() as td:
        img = os.path.join(td, "fs.img"); src = os.path.join(td, "src")
        subprocess.run(["mkfs.ext4", "-q", "-F", "-b", "4096", "-U", "a1b2c3d4-0000-4000-8000-000000002902",
                        "-E", "hash_seed=c0ffee00-0000-4000-8000-000000002902,lazy_itable_init=0,lazy_journal_init=0", img, "32M"], check=True, env=env)
        live = []; n = 0
        def write(path, b):
            open(src, "wb").write(b)
            subprocess.run(["debugfs", "-w", "-R", f"write {src} {path}", img], check=True, env=env, capture_output=True)
        def rm(path):
            subprocess.run(["debugfs", "-w", "-R", f"rm {path}", img], check=True, env=env, capture_output=True)
        for _ in range(150):
            n += 1; p = f"/f{n}"; write(p, texts[r.randrange(len(texts))] if r.random() < 0.85 else bins[r.randrange(len(bins))][: r.randrange(4096, 1 << 20)]); live.append(p)
        for v in range(10):
            for _ in range(20):   # rewrite: remove then write new content under the same name
                p = live[r.randrange(len(live))]; rm(p)
                b = texts[r.randrange(len(texts))]
                write(p, b)
            for _ in range(15):
                n += 1; p = f"/f{n}"; write(p, texts[r.randrange(len(texts))]); live.append(p)
            for _ in range(8):
                p = live.pop(r.randrange(len(live))); rm(p)
            put(d, rows, "img/fs.img", v, str(v), open(img, "rb").read())
    fin(d, rows, name)
def blk_fam(name):
    r = random.Random(2903 + SEEDOFF); d = OUT / name; d.mkdir(exist_ok=True); rows = []
    src = pool(["d-cratesrc", "d-gomod", "d-pyreq", "d-wheelbin", "d-lodash"], 4096, 4 << 20)
    img = bytearray()
    while len(img) < 48 << 20:
        img += src[r.randrange(len(src))]
    img = img[: 48 << 20]
    for v in range(10):
        for _ in range(96):
            b = r.randrange(len(img) // 4096); s = src[r.randrange(len(src))]
            o = r.randrange(max(1, len(s) - 4096)); blk = (s[o:o + 4096] + bytes(4096))[:4096]
            img[b * 4096:(b + 1) * 4096] = blk
        put(d, rows, "blk/disk.img", v, str(v), bytes(img))
    fin(d, rows, name)
def ins_fam(name):
    r = random.Random(2904 + SEEDOFF); d = OUT / name; d.mkdir(exist_ok=True); rows = []
    texts = pool(["d-cratesrc", "d-gomod", "d-pyreq"])
    log = bytearray()
    while len(log) < 8 << 20:
        log += textlines(r, texts, 60) + b"\n"
    for v in range(10):
        for _ in range(24):
            o = r.randrange(len(log)); ins = textlines(r, texts, r.randrange(4, 40))[: r.randrange(200, 2000)]
            log[o:o] = ins
        app = bytearray()
        while len(app) < 64 << 10:
            app += textlines(r, texts, 30) + b"\n"
        log += app
        put(d, rows, "log/app.log", v, str(v), bytes(log))
    fin(d, rows, name)
def repeat_fam(name):
    r = random.Random(2905 + SEEDOFF); d = OUT / name; d.mkdir(exist_ok=True); rows = []
    frags = [r.randbytes(r.randrange(2 << 10, 32 << 10)) for _ in range(300)]
    objs = [[r.randrange(300) for _ in range(r.randrange(8, 40))] for _ in range(24)]
    for v in range(3):
        for k, o in enumerate(objs):
            put(d, rows, f"rep/{k}.bin", v, str(v), b"".join(frags[i] for i in o))
            o[r.randrange(len(o))] = r.randrange(300)              # replace one fragment
            o.insert(r.randrange(len(o) + 1), r.randrange(300))    # insert one
            if len(o) > 3 and r.random() < 0.5:                    # swap two
                i, j = r.randrange(len(o)), r.randrange(len(o)); o[i], o[j] = o[j], o[i]
    fin(d, rows, name)
F = {"u-sqlite": sqlite_fam, "u-ext4": ext4_fam, "u-blk": blk_fam, "u-ins": ins_fam, "u-repeat": repeat_fam}
F.update({"c-" + k[2:]: v for k, v in list(F.items())})
for n in sys.argv[2:]:
    F[n](n)
