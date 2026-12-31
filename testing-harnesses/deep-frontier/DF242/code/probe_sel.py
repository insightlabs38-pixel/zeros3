import sys, json, subprocess, glob, shutil
from lib import *
import pyarrow as pa, pyarrow.parquet as pq, pyarrow.compute as pc
s = Srv(9424, "/home/user/lab/st-sel", sys.argv[1])
import s3fs
fs = s3fs.S3FileSystem(key=A, secret=K, client_kwargs={"endpoint_url": s.ep, "region_name": "us-east-1"}); fs.mkdir("wh")
sp = spark(s)
q = lambda x: sp.sql(x).collect()
q("create namespace if not exists z.n")
q("create table z.n.t (id bigint, cat string, v double, note string) using iceberg partitioned by (cat) tblproperties ('format-version'='2','write.delete.mode'='merge-on-read','write.update.mode'='merge-on-read','write.parquet.row-group-size-bytes'='65536','write.parquet.page-size-bytes'='8192')")
q("insert into z.n.t select id, cast(id % 3 as string), id*1.5, case when id % 7 = 0 then null else concat('n', id) end from range(0,200000)")
q("delete from z.n.t where id % 10 = 0 or (id > 50000 and id < 60000)")
q("update z.n.t set v = -1, note = 'upd' where id between 1000 and 1100")
W, Wsql = "v < 30000 AND note IS NOT NULL", "v < 30000 and note is not null"
want = q(f"select id, v, note from z.n.t where {Wsql}")
print("spark rows", len(want))
T = s.z("table", "list"); T = (T if isinstance(T, list) else [T])[0]["table"]
r = subprocess.run([s.bin, "view", "open", "-endpoint", s.ep, "-where", W, "-columns", "id,v,note", "t=tree:" + T], capture_output=True, text=True)
if r.returncode: print(r.stderr); raise SystemExit
v = json.loads(r.stdout); sel = v["members"][0]["selected"]; print("selected", sel)
out = "/home/user/lab/selcopy"; shutil.rmtree(out, ignore_errors=True)
r = subprocess.run([s.bin, "view", "copy", "-endpoint", s.ep, "-out", out, v["view"]], capture_output=True, text=True); print(r.stderr[-300:])
files = sorted(glob.glob(out + "/**/*.parquet", recursive=True))
tabs = [pq.read_table(f, columns=["id", "v", "note"]) for f in files]
got = pa.concat_tables(tabs, promote_options="permissive")
got = got.filter(pc.and_(pc.less(got["v"], 30000), pc.is_valid(got["note"])))
a = sorted((r.id, r.v, r.note) for r in want); b = sorted(zip(*[got[c].to_pylist() for c in ("id", "v", "note")]))
print("selection rows", len(b), "equal", a == b)
