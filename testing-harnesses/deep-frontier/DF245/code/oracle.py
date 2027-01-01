#!/usr/bin/env python3
"""oracle.py RECORDS.jsonl QUERIES.jsonl: asks SQLite every query of the DF245 lab and compares digests of all pages.
RECORDS: lines {"key": ..., "value": {...}} of the last generation (records scan -values prints them so; the last line of a key counts).
An answer's digest is SHA-256 over key, newline, value, newline of every record in the index's order. Nothing of zeros3 is used."""
import sys, json, sqlite3, hashlib, re
db = sqlite3.connect(":memory:")
db.execute("create table r(k text primary key, v text)")
def rows():
    for line in open(sys.argv[1], encoding="utf-8"):
        # the value's own bytes: what stands after "value": up to the last brace
        x = json.loads(line)
        v = x["value"]
        yield x["key"], v if isinstance(v, str) else line[line.index('"value":') + 8:].rstrip("\n")[:-1]
db.executemany("insert or replace into r values(?,?)", rows())
def rank(f):  # missing < null < values
    return "case json_type(v,'%s') when 'null' then 1 else case when json_type(v,'%s') is null then 0 else 2 end end" % (f, f)
ok = bad = 0
for line in open(sys.argv[2], encoding="utf-8"):
    q = json.loads(line)
    order, conds, args = [], [], []
    paths = ["$.\"%s\"" % f["path"] for f in q["fields"]]
    val = lambda p: "json_extract(v,'%s')" % p
    for p, f in zip(paths, q["fields"]):
        d = " desc" if f.get("descending", False) != q["reverse"] else ""
        order += [rank(p) + d, val(p) + d]
    def bound(p, f, x, op):
        if x is None or x == {"missing": True}:
            conds.append("%s %s %d" % (rank(p), op, 0 if x else 1))
        elif op == "=":
            conds.append("%s = ?" % val(p)); args.append(x)
        else:
            conds.append("((%s) * 1 %s 2 or (%s) = 2 and %s %s ?)" % (rank(p), op[0], rank(p), val(p), op)); args.append(x)
    for p, f, x in zip(paths, q["fields"], q["eq"]):
        bound(p, f, x, "=")
    if len(q["eq"]) < len(paths):
        p, f = paths[len(q["eq"])], q["fields"][len(q["eq"])]
        for end, ops in (("from", (">=", ">")), ("to", ("<=", "<"))):
            if end in q:
                x, ex = q[end]
                bound(p, f, x, ops[ex])
                if end == "to" and "from" not in q and x is not None and x != {"missing": True}:
                    conds.append("(%s) = 2" % rank(p))
    key = " desc" if q["reverse"] else ""
    sql = "select k, v from r %s order by %s, k%s" % ("where " + " and ".join(conds) if conds else "", ", ".join(order), key)
    h, n = hashlib.sha256(), 0
    for k, v in db.execute(sql, args):
        h.update(("%s\n%s\n" % (k, v)).encode()); n += 1
    if n == q["rows"] and h.hexdigest() == q["sha256"]:
        ok += 1
    else:
        bad += 1
        print("DIFFERS", n, q)
print("%s: SQLite %s: %d records, %d queries the same, %d not" % (sys.argv[2], sqlite3.sqlite_version, db.execute("select count(*) from r").fetchone()[0], ok, bad))
sys.exit(bad > 0)
