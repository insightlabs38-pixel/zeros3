# Builds a SQLite database from the pinned caniuse data.json (authentic data,
# real SQLite page format). Usage: python3 -I mk_sqlite.py data.json out.sqlite
import json, sqlite3, sys
d = json.load(open(sys.argv[1]))
db = sqlite3.connect(sys.argv[2])
db.execute("PRAGMA page_size=4096")
db.execute("CREATE TABLE features(id TEXT PRIMARY KEY, title TEXT, description TEXT, spec TEXT, status TEXT, categories TEXT, notes TEXT)")
db.execute("CREATE TABLE support(feature TEXT, browser TEXT, version TEXT, flag TEXT)")
db.execute("CREATE INDEX support_fb ON support(feature, browser)")
for fid, f in sorted(d["data"].items()):
    db.execute("INSERT INTO features VALUES(?,?,?,?,?,?,?)", (fid, f.get("title"), f.get("description"), f.get("spec"), f.get("status"), ",".join(f.get("categories", [])), f.get("notes")))
    for b, vs in sorted(f.get("stats", {}).items()):
        for v, flag in vs.items():
            db.execute("INSERT INTO support VALUES(?,?,?,?)", (fid, b, v, flag))
db.commit()
db.execute("VACUUM")
db.close()
