"""Build a deterministic 4-KiB-page SQLite holdout, separate from the project."""
import hashlib,sqlite3,sys
from pathlib import Path
p=Path(sys.argv[1])
if p.exists():
 raise SystemExit("holdout output must be a new file")
db=sqlite3.connect(p)
db.execute("pragma page_size=4096")
db.execute("create table events(id integer primary key, zone integer, label text, fields text, opaque blob)")
with db:
 for i in range(3400):
  prefix=f'cohort {i%11}: processing record type {i%23}'
  item=('area=%02d;field=%03d;comment=ordinary structured application event. '%(i%17,i%193))*18
  token=hashlib.shake_256(str(i).encode()).digest(96+(i%8)*16)
  db.execute("insert into events values(?,?,?,?,?)",(i,i%11,prefix,item,token))
 db.execute("create index zone_label on events(zone,label)")
assert db.execute("pragma integrity_check").fetchone()==("ok",)
db.close()
