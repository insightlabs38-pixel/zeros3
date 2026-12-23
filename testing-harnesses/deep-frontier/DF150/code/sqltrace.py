#!/usr/bin/env python3
"""Record what SQLite really does to its files, as operations for the lab's `trace` workload.
usage: sqltrace.py OUT.jsonl SEED TRANSACTIONS delete|wal
Runs a small order-entry workload under strace and turns the calls on the database directory into JSON lines."""
import base64, json, os, re, subprocess, sys, tempfile
if sys.argv[1] == "--work":
    import random, sqlite3
    path, seed, n, mode = sys.argv[2], int(sys.argv[3]), int(sys.argv[4]), sys.argv[5]
    r = random.Random(seed); c = sqlite3.connect(path, isolation_level=None)
    c.execute(f"pragma journal_mode={mode}"); c.execute("pragma synchronous=full")
    c.execute("create table item(id integer primary key, name text, qty int, price real)")
    c.execute("create table ord(id integer primary key, item int, n int, note text)"); c.execute("create index oi on ord(item)")
    c.execute("begin")
    for i in range(20000): c.execute("insert into item values(?,?,?,?)", (i, f"item {i} {r.random()}", r.randrange(1000), r.random()))
    c.execute("commit")
    for t in range(n):
        c.execute("begin")
        for _ in range(r.randrange(1, 6)):
            i = min(int(r.paretovariate(1.1) * 7), 19999)
            c.execute("update item set qty=qty-1 where id=?", (i,)); c.execute("insert into ord(item,n,note) values(?,?,?)", (i, r.randrange(9), "x" * r.randrange(120)))
        if t % 10 == 9: c.execute("delete from ord where id=(select min(id) from ord)")
        c.execute("commit")
    c.close(); sys.exit()
out, seed, n, mode = sys.argv[1:5]
d = tempfile.mkdtemp(); log = d + ".strace"
subprocess.run(["strace", "-f", "-xx", "-s", "1000000", "-o", log, "-e", "trace=openat,pwrite64,ftruncate,fsync,fdatasync,unlink,close",
                sys.executable, sys.argv[0], "--work", d + "/db", seed, n, mode], check=True)
raw = lambda s: bytes.fromhex(s.replace("\\x", "")); fd, ops = {}, []
for l in open(log):
    m = re.match(r"\d+\s+(\w+)\((.*)\)\s+= (-?\d+)", l)
    if not m or int(m[3]) < 0: continue
    f, a, ret = m[1], m[2], int(m[3])
    if f == "openat":
        p = raw(re.search(r'"([^"]*)"', a)[1]).decode()
        if p.startswith(d + "/") and not p.endswith("-shm"): fd[ret] = p[len(d) + 1:]
        else: fd.pop(ret, None)
        continue
    if f == "unlink":
        p = raw(re.search(r'"([^"]*)"', a)[1]).decode()
        if p.startswith(d + "/") and not p.endswith("-shm"): ops.append({"op": "remove", "path": p[len(d) + 1:]})
        continue
    k = int(a.split(",")[0])
    if k not in fd: continue
    if f == "close": fd.pop(k)
    elif f == "pwrite64":
        b = raw(re.search(r'"([^"]*)"', a)[1]); ops.append({"op": "write", "path": fd[k], "offset": int(a.rsplit(",", 1)[1]), "data": base64.b64encode(b).decode()})
    elif f == "ftruncate": ops.append({"op": "truncate", "path": fd[k], "size": int(a.split(",")[1])})
    else: ops.append({"op": "sync", "path": fd[k]})
with open(out, "w") as o:
    for x in ops: o.write(json.dumps(x) + "\n")
with open(d + "/db", "rb") as a, open(out + ".db", "wb") as b: b.write(a.read())
print(len(ops), "operations,", sum(x["op"] == "sync" for x in ops), "syncs,", sum(len(x.get("data", "")) * 3 // 4 for x in ops), "bytes written, database", os.path.getsize(d + "/db"))
